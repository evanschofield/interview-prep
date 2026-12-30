import { createMemoryHistory } from "@tanstack/react-router";
import { configure, fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, beforeEach, expect, test } from "vitest";

import type { Schemas } from "../../api/client";
import { App } from "../../App";
import { server } from "../../mocks/server";
import { createAppRouter } from "../../shell/routes";
import { limitSelection, resetDrafts, updateDraft } from "./drafts";

configure({ asyncUtilTimeout: 5000 });

const encoder = new TextEncoder();
let requests: { method: string; path: string; body: unknown }[] = [];
const chats = () =>
  requests
    .filter(({ path }) => path === "/tutor/chat")
    .map(({ body }) => body as Schemas["ChatRequest"]);

beforeEach(() => {
  requests = [];
  server.events.on("request:start", async ({ request }) => {
    const copy = request.clone();
    const path = new URL(copy.url).pathname.replace("/api/v1", "");
    const entry = { method: copy.method, path, body: undefined as unknown };
    requests.push(entry);
    const text = await copy.text();
    if (text) entry.body = JSON.parse(text);
  });
});
afterEach(() => {
  server.events.removeAllListeners();
  localStorage.clear();
  resetDrafts();
});

async function open(path = "/problems/seat-holds") {
  const router = createAppRouter(createMemoryHistory({ initialEntries: [path] }));
  const view = render(<App router={router} />);
  await userEvent.click(await screen.findByRole("button", { name: "Tutor" }));
  const panel = within(screen.getByRole("complementary", { name: "Tutor" }));
  const box = await panel.findByRole("textbox", { name: "Message" });
  await waitFor(() => {
    expect(requests.some((r) => r.path === "/tutor/status")).toBe(true);
  });
  return { router, panel, box, view };
}

/** Replaces the chat endpoint with a stream that the test controls. */
function controlledChat() {
  const calls: {
    send: (event: string, data: unknown) => void;
    close: () => void;
    signal: AbortSignal;
  }[] = [];
  server.use(
    http.post("*/api/v1/tutor/chat", ({ request }) => {
      let controller!: ReadableStreamDefaultController<Uint8Array>;
      const stream = new ReadableStream<Uint8Array>({
        start: (c) => {
          controller = c;
        },
      });
      calls.push({
        send: (event, data) => {
          controller.enqueue(encoder.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`));
        },
        close: () => {
          controller.close();
        },
        signal: request.signal,
      });
      return new HttpResponse(stream, { headers: { "Content-Type": "text/event-stream" } });
    }),
  );
  return calls;
}

test("sends a question, shows the reply and announces it once", async () => {
  const { panel, box } = await open();
  expect(await panel.findByText("No messages on this page yet")).toBeVisible();
  await userEvent.type(box, "First line{Shift>}{Enter}{/Shift}second line{Enter}");
  expect(box).toHaveValue("");
  expect(await panel.findByText(/What does your code do when there is/)).toBeVisible();
  expect(panel.getByText(/First line\s+second line/)).toBeVisible();
  await waitFor(() => {
    expect(
      [...document.querySelectorAll("[aria-live=polite]")].map((e) => e.textContent).join(""),
    ).toContain("The tutor replied: Start with the smallest input.");
  });
  // Exactly what the contract allows, with no flag about the state of the problem.
  expect(chats()).toEqual([
    {
      page: { page_type: "problem", page_id: "seat-holds" },
      message: "First line\nsecond line",
      language: "python",
      code: expect.stringContaining("def held_count") as string,
      retry: false,
    },
  ]);
});

test("doesn't send an empty message, a long one or an unfinished composition", async () => {
  const { panel, box } = await open();
  const send = panel.getByRole("button", { name: "Send" });
  await userEvent.type(box, "   {Enter}");
  expect(send).toBeDisabled();

  fireEvent.change(box, { target: { value: "a".repeat(3700) } });
  expect(panel.getByText("3,700 of 4,000 characters")).toBeVisible();
  await waitFor(() => {
    expect(send).toBeEnabled();
  });
  fireEvent.keyDown(box, { key: "Enter", isComposing: true });
  fireEvent.keyDown(box, { key: "Enter", keyCode: 229 });

  fireEvent.change(box, { target: { value: "a".repeat(4001) } });
  expect(panel.getByText(/4,001 of 4,000 characters. Shorten/)).toBeVisible();
  expect(box).toBeInvalid();
  fireEvent.keyDown(box, { key: "Enter" });
  expect(send).toBeDisabled();
  expect(chats()).toEqual([]);
});

test("shows the queue, then replaces withdrawn text and explains it", async () => {
  const calls = controlledChat();
  const { panel, box } = await open();
  await userEvent.type(box, "Help{Enter}");
  await waitFor(() => {
    expect(calls).toHaveLength(1);
  });
  calls[0]?.send("queued", { position: 2 });
  expect(await panel.findByText("Waiting in the queue, position 2.")).toBeVisible();
  calls[0]?.send("delta", { text: "The answer is to" });
  expect(await panel.findByText("The answer is to")).toBeVisible();
  expect(panel.queryByText(/Waiting in the queue/)).toBeNull();
  calls[0]?.send("replace", { text: "What have " });
  calls[0]?.send("delta", { text: "you tried?" });
  expect(await panel.findByText("What have you tried?")).toBeVisible();
  expect(panel.queryByText(/The answer is to/)).toBeNull();
  expect(panel.getByText(/first version of this reply was withdrawn/)).toBeVisible();
});

test("Stop ends the request, and Retry reuses the saved question", async () => {
  const { panel, box } = await open();
  await userEvent.type(box, "mock:slow Where do I start?{Enter}");
  expect(await panel.findByText(/^Start/)).toBeVisible();
  await userEvent.click(panel.getByRole("button", { name: "Stop" }));
  expect(box).toHaveFocus();
  expect(await panel.findByText(/This part of the reply isn't saved/)).toBeVisible();
  await userEvent.click(await panel.findByRole("button", { name: "Retry" }));
  await waitFor(() => {
    expect(chats().map(({ retry }) => retry)).toEqual([false, true]);
  });
  expect(panel.getAllByText(/Where do I start/)).toHaveLength(1);
});

test("a retry that fails keeps the earlier reply", async () => {
  const { panel } = await open("/problems/shortest-return");
  expect(await panel.findByText(/Which two positions matter/)).toBeVisible();
  const calls = controlledChat();
  await userEvent.click(await panel.findByRole("button", { name: "Retry" }));
  await waitFor(() => {
    expect(calls).toHaveLength(1);
  });
  expect(panel.queryByText(/Which two positions matter/)).toBeNull();
  calls[0]?.send("error", { code: "tutor_unavailable", message: "It broke." });
  expect(await panel.findByText("It broke. The earlier reply is kept.")).toBeVisible();
  expect(panel.getByText(/Which two positions matter/)).toBeVisible();
});

test("a dropped connection offers Retry", async () => {
  const { panel, box } = await open();
  await userEvent.type(box, "mock:dropped Help{Enter}");
  expect(await panel.findByText(/connection closed before the reply was finished/)).toBeVisible();
  expect(await panel.findByRole("button", { name: "Retry" })).toBeEnabled();
});

test("a question that was never saved is sent as new, not as a retry of the one before", async () => {
  const { panel, box } = await open("/problems/shortest-return");
  server.use(http.post("*/api/v1/tutor/chat", () => HttpResponse.error(), { once: true }));
  await userEvent.type(box, "A new question{Enter}");
  expect(await panel.findByText(/Can't reach the backend/)).toBeVisible();
  await userEvent.click(await panel.findByRole("button", { name: "Retry" }));
  await waitFor(() => {
    expect(chats().map(({ retry, message }) => [retry, message])).toEqual([
      [false, "A new question"],
      [false, "A new question"],
    ]);
  });
  expect(await panel.findByText(/What does your code do/)).toBeVisible();
});

test("a refused question goes back to the message box", async () => {
  const { panel, box } = await open();
  await userEvent.type(box, "mock:busy Help{Enter}");
  expect(await panel.findByText(/too many questions waiting/)).toBeVisible();
  expect(box).toHaveValue("mock:busy Help");
  expect(panel.queryByRole("list", { name: "Conversation" })).toBeNull();
});

test("leaving the page and closing the panel end the request", async () => {
  const calls = controlledChat();
  const { panel, box, router } = await open();
  await userEvent.type(box, "One{Enter}");
  await waitFor(() => {
    expect(calls).toHaveLength(1);
  });
  calls[0]?.send("delta", { text: "Late reply" });
  expect(await panel.findByText("Late reply")).toBeVisible();
  await router.navigate({ to: "/learn" });
  expect(await panel.findByText(/What should I study first/)).toBeVisible();
  expect(calls[0]?.signal.aborted).toBe(true);
  expect(panel.queryByText("Late reply")).toBeNull();

  await userEvent.type(panel.getByRole("textbox", { name: "Message" }), "Two{Enter}");
  await waitFor(() => {
    expect(calls).toHaveLength(2);
  });
  await userEvent.click(panel.getByRole("button", { name: "Close tutor" }));
  await waitFor(() => {
    expect(calls[1]?.signal.aborted).toBe(true);
  });
});

test("Clear asks first and deletes only this page", async () => {
  const { panel, router } = await open("/problems/shortest-return");
  await panel.findByText(/Which two positions matter/);
  await userEvent.click(panel.getByRole("button", { name: "Clear" }));
  await userEvent.click(await screen.findByRole("button", { name: "Cancel" }));
  expect(requests.some(({ method }) => method === "DELETE")).toBe(false);
  await userEvent.click(panel.getByRole("button", { name: "Clear" }));
  await userEvent.click(await screen.findByRole("button", { name: "Delete conversation" }));
  expect(await panel.findByText("No messages on this page yet")).toBeVisible();
  await router.navigate({ to: "/learn" });
  expect(await panel.findByText(/What should I study first/)).toBeVisible();
});

test("says what the tutor does on the page", async () => {
  const unsolved = await open("/problems/shortest-return");
  expect(await unsolved.panel.findByText(/doesn't give the answer until you solve/)).toBeVisible();
  unsolved.view.unmount();
  localStorage.clear();
  const solved = await open("/problems/seat-holds");
  expect(await solved.panel.findByText(/can discuss full solutions/)).toBeVisible();
});

test.each([
  ["loading", /You can already send a question/, true],
  ["unloaded", /Send a question to load it/, true],
  ["unavailable", /Check in Settings that a model is downloaded/, false],
  ["off", /Turn it on in Settings/, false],
] as const)("explains the state %s", async (state, text, canSend) => {
  server.use(
    http.get("*/api/v1/tutor/status", () =>
      HttpResponse.json<Schemas["TutorStatus"]>({ state, queue_length: 0 }),
    ),
  );
  updateDraft("app/app", { text: "Hello" });
  const router = createAppRouter(createMemoryHistory({ initialEntries: ["/"] }));
  render(<App router={router} />);
  await userEvent.click(await screen.findByRole("button", { name: "Tutor" }));
  expect(await screen.findByText(text)).toBeVisible();
  expect(await screen.findByText(/What should I study first/)).toBeVisible();
  const send = screen.queryByRole("button", { name: "Send" });
  if (canSend) expect(send).toBeEnabled();
  else if (state === "off") expect(send).toBeNull();
  else expect(send).toBeDisabled();
});

test("warms the model once for each page with the panel open", async () => {
  const warmed = () =>
    requests.filter(({ path }) => path === "/tutor/warm").map(({ body }) => body);
  const { router } = await open("/problems/seat-holds");
  await waitFor(() => {
    expect(warmed()).toEqual([{ page_type: "problem", page_id: "seat-holds" }]);
  });
  await router.navigate({ to: "/learn" });
  await waitFor(() => {
    expect(warmed()).toHaveLength(2);
  });
});

test("a panel that is still open from last time doesn't warm the model on page load", async () => {
  localStorage.setItem("tutor-open", "true");
  Object.defineProperty(navigator, "userActivation", {
    value: { hasBeenActive: false },
    configurable: true,
  });
  try {
    render(<App router={createAppRouter(createMemoryHistory({ initialEntries: ["/"] }))} />);
    expect(await screen.findByText(/What should I study first/)).toBeVisible();
    await new Promise((resolve) => setTimeout(resolve, 500));
    expect(requests.some(({ path }) => path === "/tutor/warm")).toBe(false);
  } finally {
    Reflect.deleteProperty(navigator, "userActivation");
  }
});

test("shortens a selection without cutting a character", () => {
  expect(limitSelection("short")).toBe("short");
  expect(limitSelection("a".repeat(2500))).toHaveLength(2000);
  expect(limitSelection("a".repeat(1999) + "\ud83d\ude80")).toBe("a".repeat(1999));
});
