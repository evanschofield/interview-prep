import { expect, type Page } from "@playwright/test";

import type { Schemas } from "../../../api/client";
import {
  announced,
  answer,
  expectAccessible,
  expectNoSidewaysScroll,
  expectOnlyFailedRequests,
  failure,
  NO_BACKEND,
  SHOTS,
  SIZES,
  test,
  type Answer,
} from "../../home/e2e/support";
import * as fx from "../../../mocks/fixtures";

const NOW = Date.UTC(2026, 0, 15, 12);
const PROMPT = "/system-design/clinic-reminders";
const TABLE = `| Item | Size |\n|---|---|\n| ${"wide ".repeat(8)} | \`${"x".repeat(80)}\` |`;

const notes: Schemas["DesignStages"] = {
  ...fx.emptyStages,
  requirements: "Send reminders within 5 minutes.\nNever for canceled appointments.",
  estimates: "12 million a day, 140 a second. The peak is higher.",
};
const prompt = (change: Partial<Schemas["DesignPrompt"]> = {}): Schemas["DesignPrompt"] => ({
  ...fx.designPrompt,
  prompt: `${fx.designPrompt.prompt}\n\n- Text messages\n- Email\n\n${TABLE}`,
  clarifications: [
    ...fx.designPrompt.clarifications,
    { question: "Is `at least once` enough?", answer: "Yes. A **missing** reminder is worse." },
  ],
  ...change,
});
const stages = ["requirements", "estimates", "api", "data_model", "high_level", "deep_dives"];
const review = (change: Partial<Schemas["DesignReview"]> = {}): Schemas["DesignReview"] => ({
  ...fx.designReview,
  canvas: null,
  rubric: stages.flatMap((stage) =>
    [1, 2].map((n) => ({
      id: `${stage}-${String(n)}`,
      stage,
      criterion: `Explains point ${String(n)} with \`O(n)\` in mind`,
      look_for: "About 12 million reminders a day, or **roughly 140** a second.",
    })),
  ),
  sample_answer: {
    ...fx.designReview.sample_answer,
    data_model: `Two tables.\n\n${TABLE}\n\n\`\`\`sql\nSELECT id FROM reminders;\n\`\`\``,
    high_level: "1. A **consumer** reads events.\n2. A **scheduler** claims reminders.",
  },
  notes,
  marks: {},
  ...change,
});

/** Plays the part of the backend that decides what is open. */
async function open(page: Page, answers: Record<string, Answer> = {}, start = prompt()) {
  const saved: Schemas["DesignAttempt"][] = [];
  let current = start;
  await answer(page, {
    "GET /design-prompts": [fx.designPrompt],
    [`GET /design-prompts/clinic-reminders`]: (route) => route.fulfill({ json: current }),
    [`PUT /design-prompts/clinic-reminders/attempt`]: (route) => {
      const attempt = route.request().postDataJSON() as Schemas["DesignAttempt"];
      saved.push(attempt);
      current = { ...current, status: "in_progress", attempt };
      return route.fulfill({ status: 204 });
    },
    "POST /design-prompts/clinic-reminders/review": (route) => {
      current = { ...current, status: "reviewed", attempt: null };
      return route.fulfill({ json: review({ notes: saved.at(-1)?.notes ?? notes }) });
    },
    "GET /design-prompts/clinic-reminders/review": review(),
    "PUT /design-prompts/clinic-reminders/review/marks": (route) => route.fulfill({ status: 204 }),
    "GET /tutor/conversations/design/clinic-reminders": [],
    ...answers,
  });
  await page.goto(NO_BACKEND + PROMPT);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText("Clinic appointment reminders");
  return saved;
}
const drawing = (page: Page) => page.locator(".excalidraw canvas.interactive");
async function draw(page: Page) {
  const box = await drawing(page).boundingBox();
  if (!box) throw new Error("No canvas.");
  const [x, y] = [box.x + box.width / 2, box.y + box.height / 2];
  await page.getByTestId("toolbar-rectangle").locator("..").click();
  await page.mouse.move(x - 80, y - 40);
  await page.mouse.down();
  await page.mouse.move(x + 80, y + 40, { steps: 4 });
  await page.mouse.up();
}

for (const [width, height] of SIZES) {
  test(`system design looks right at ${String(width)}px`, async ({ page }) => {
    const shot = (name: string) =>
      page.screenshot({ path: `${SHOTS}/${name}-${String(width)}.png` });
    await page.setViewportSize({ width, height });
    await open(page);
    await page.getByRole("button", { name: "Show the first question" }).click();
    await page.getByRole("button", { name: "Show the next question" }).click();
    await expect(page.getByText("A missing reminder is worse.")).toBeVisible();
    await expect(page.getByRole("button", { name: /^Show the/ })).toHaveCount(0);
    await page.getByRole("textbox", { name: "Notes on Requirements" }).fill(notes.requirements);
    await page.getByRole("button", { name: "Start 45-minute timer" }).click();
    await expect(page.getByText("Saved", { exact: true })).toBeVisible();
    await shot("design-notes");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);

    await page.getByRole("tab", { name: "Canvas" }).click();
    await draw(page);
    await expect(page.getByText("Saved", { exact: true })).toBeVisible();
    await shot("design-canvas");
    await expectAccessible(page, { exclude: ".excalidraw" });
    await expectNoSidewaysScroll(page);

    await page.getByRole("button", { name: "Finish and review" }).click();
    await expect(page.getByRole("alertdialog")).toContainText("6 of 7 stages have no notes.");
    await shot("design-finish");
    await expectAccessible(page, { popup: true, exclude: ".excalidraw" });
    await page.getByRole("alertdialog").getByRole("button", { name: "Finish and review" }).click();
    await expect(page.getByRole("heading", { name: "Rubric" })).toBeVisible();
    await page.getByRole("radio", { name: "Partly" }).first().check();
    await shot("design-rubric");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
    await page.getByRole("tab", { name: "Sample answer" }).click();
    await shot("design-sample");
    await expectAccessible(page);
    // Wide tables scroll by keyboard.
    const table = page.getByRole("tabpanel").getByRole("table");
    const scroller = table.locator("xpath=ancestor::*[@tabindex='0'][1]");
    await scroller.focus();
    await page.keyboard.press("ArrowRight");
    await expect.poll(() => scroller.evaluate((element) => element.scrollLeft)).toBeGreaterThan(0);

    await page.goto(`${NO_BACKEND}/system-design`);
    await expect(page.getByRole("table")).toBeVisible();
    await shot("design-list");
    await expectAccessible(page);
  });
}

test("notes and canvas come back after a reload, and the shapes are saved", async ({ page }) => {
  const saved = await open(page);
  await page.getByRole("textbox", { name: "Notes on API" }).fill("POST /reminders");
  await page.getByRole("tab", { name: "Canvas" }).click();
  await draw(page);
  await expect
    .poll(() => (saved.at(-1)?.canvas as { elements?: unknown[] } | null)?.elements?.length)
    .toBe(1);
  expect(saved.at(-1)?.notes.api).toBe("POST /reminders");
  await page.reload();
  await expect(page.getByRole("textbox", { name: "Notes on API" })).toHaveValue("POST /reminders");
  await page.getByRole("tab", { name: "Canvas" }).click();
  await expect(drawing(page)).toBeVisible();
  await page.waitForTimeout(1_500);
  // Opening the canvas is no change, so it saves nothing.
  const count = saved.length;
  await draw(page);
  await expect.poll(() => saved.length).toBeGreaterThan(count);
  expect((saved.at(-1)?.canvas as { elements?: unknown[] } | null)?.elements).toHaveLength(2);
});

test("a failed save is visible and comes back", async ({ page, log }) => {
  let refuse = true;
  const texts: string[] = [];
  await open(page, {
    "PUT /design-prompts/clinic-reminders/attempt": (route) => {
      if (refuse) return failure(500, "internal", "The disk is full.")(route);
      texts.push((route.request().postDataJSON() as Schemas["DesignAttempt"]).notes.api);
      return route.fulfill({ status: 204 });
    },
  });
  await page.getByRole("textbox", { name: "Notes on API" }).fill("GET /x");
  await expect(page.getByRole("alert")).toContainText("Your work isn't saved. The disk is full.");
  await page.screenshot({ path: `${SHOTS}/design-unsaved-1440.png` });
  await expectAccessible(page);

  // A review of notes that aren't saved would show old notes.
  await page.getByRole("button", { name: "Finish and review" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Finish and review" }).click();
  await expect(page.getByText("Can't open the review. The disk is full.").first()).toBeVisible();

  // Another page and back.
  await page.getByRole("link", { name: "Learn", exact: true }).click();
  await page.goBack();
  await expect(page.getByRole("textbox", { name: "Notes on API" })).toHaveValue("GET /x");
  refuse = false;
  await page.getByRole("alert").getByRole("button", { name: "Try again" }).click();
  await expect(page.getByText("Saved", { exact: true })).toBeVisible();
  expect(texts).toEqual(["GET /x"]);
  expectOnlyFailedRequests(log);
});

test("the canvas leads to no other site", async ({ page, context }) => {
  const saved = await open(page);
  await page.getByRole("tab", { name: "Canvas" }).click();
  await expect(drawing(page)).toBeVisible();
  const outside = page.locator(".excalidraw a[href^=http]:visible");
  await expect(outside).toHaveCount(0);
  await expect(page.locator(".default-sidebar-trigger")).toBeHidden();

  await page.getByTestId("main-menu-trigger").click();
  await expect(page.getByTestId("image-export-button")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/design-canvas-menu-1440.png` });
  await expect(outside).toHaveCount(0);
  await page.getByTestId("help-menu-item").click();
  await expect(page.getByRole("dialog")).toBeVisible();
  await expect(outside).toHaveCount(0);
  await page.screenshot({ path: `${SHOTS}/design-canvas-help-1440.png` });
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toHaveCount(0);

  await page.getByTitle("More tools").click();
  await expect(page.getByTestId("toolbar-frame")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/design-canvas-tools-1440.png` });
  await expect(page.getByText("Web Embed")).toBeHidden();
  await expect(page.getByText("Mermaid to Excalidraw")).toBeHidden();
  await expect(page.getByText("Generate")).toBeHidden();
  await page.keyboard.press("Escape");

  // Text from a website with a picture in it. The log fixture fails on a request to another host.
  await context.grantPermissions(["clipboard-read", "clipboard-write"]);
  await page.evaluate(() =>
    navigator.clipboard.write([
      new ClipboardItem({
        "text/html": new Blob(['<p>Hi</p><img src="https://example.com/a.png">'], {
          type: "text/html",
        }),
        "text/plain": new Blob(["Hi"], { type: "text/plain" }),
      }),
    ]),
  );
  await drawing(page).click();
  await page.keyboard.press("Control+V");
  await expect
    .poll(() => (saved.at(-1)?.canvas as { elements?: { text?: string }[] } | null)?.elements)
    .toMatchObject([{ type: "text", text: "Hi" }]);
  await page.evaluate(() => navigator.clipboard.writeText("https://www.youtube.com/watch?v=abc"));
  await page.keyboard.press("Control+V");
  await page.waitForTimeout(1_000);
  await expect(page.locator(".excalidraw iframe")).toHaveCount(0);
});

test("a large canvas opens and can be changed", async ({ page }) => {
  const elements = Array.from({ length: 4_000 }, (_, index) => ({
    id: `e${String(index)}`,
    type: index % 2 ? "rectangle" : "ellipse",
    x: (index % 80) * 120,
    y: Math.floor(index / 80) * 90,
    width: 100,
    height: 60,
    seed: index + 1,
    version: 1,
    versionNonce: index,
  }));
  const saved = await open(
    page,
    {},
    prompt({
      status: "in_progress",
      attempt: { notes, canvas: { elements } },
    }),
  );
  const start = Date.now();
  await page.getByRole("tab", { name: "Canvas" }).click();
  await expect(drawing(page)).toBeVisible();
  await expect(page.getByText("Loading scene")).toHaveCount(0);
  expect(Date.now() - start).toBeLessThan(10_000);
  await page.screenshot({ path: `${SHOTS}/design-canvas-large-1440.png` });
  await page.getByTestId("toolbar-rectangle").locator("..").click();
  await draw(page);
  await expect
    .poll(() => (saved.at(-1)?.canvas as { elements?: unknown[] } | null)?.elements?.length)
    .toBe(4_001);
});

const shape = (id: string, more: object = {}) => ({
  id,
  type: "rectangle",
  x: 0,
  y: 0,
  width: 200,
  height: 100,
  seed: 1,
  version: 1,
  versionNonce: 1,
  ...more,
});

for (const [width, height] of SIZES) {
  test(`the review shows the drawing at ${String(width)}px, and it can't be changed`, async ({
    page,
  }) => {
    await page.setViewportSize({ width, height });
    await page.addInitScript(() => {
      // The browser's own save dialog would wait for an answer.
      Object.assign(window, {
        showSaveFilePicker: ({ suggestedName }: { suggestedName: string }) => {
          document.documentElement.dataset["exported"] = suggestedName;
          return Promise.resolve({
            createWritable: () =>
              Promise.resolve({ write: () => Promise.resolve(), close: () => Promise.resolve() }),
          });
        },
      });
    });
    const canvas = {
      elements: [
        shape("a"),
        shape("b", { x: 300, type: "ellipse" }),
        shape("c", { y: 200, type: "embeddable", link: "https://example.com" }),
        shape("d", { y: 200, type: "image", fileId: "f1", status: "saved" }),
      ],
      files: { f1: { id: "f1", mimeType: "image/png", dataURL: "https://example.com/a.png" } },
    };
    const loaded: string[] = [];
    page.on("request", (request) => {
      if (/excalidraw/i.test(request.url())) loaded.push(request.url());
    });
    const saved = await open(
      page,
      { "GET /design-prompts/clinic-reminders/review": review({ canvas }) },
      prompt({ status: "reviewed" }),
    );
    await expect(page.getByText("Send reminders within 5 minutes.")).toBeVisible();
    await expect(page.getByRole("heading", { name: "Rubric" })).toBeVisible();
    expect(loaded).toEqual([]);
    await page.screenshot({ path: `${SHOTS}/design-review-notes-${String(width)}.png` });
    await expectAccessible(page);

    // With the keyboard only: into the drawing, around in it and out again.
    await page.getByRole("tab", { name: "Notes" }).focus();
    await page.keyboard.press("ArrowRight");
    await expect(drawing(page)).toBeVisible();
    await expect(page.getByText("Loading scene")).toHaveCount(0);
    await expect(page.getByRole("heading", { name: "Rubric" })).toBeVisible();
    await page.waitForTimeout(500);
    await page.screenshot({ path: `${SHOTS}/design-review-canvas-${String(width)}.png` });
    await expectAccessible(page, { exclude: ".excalidraw" });
    await expectNoSidewaysScroll(page);
    const board = page.locator(".excalidraw-container");
    const divider = page.getByRole("separator", { name: "Resize notes and review" });
    const tabTo = async (target: typeof board, key: string) => {
      for (let presses = 0; presses < 20; presses++) {
        await page.keyboard.press(key);
        if (await target.evaluate((element) => element === document.activeElement)) return;
      }
      throw new Error(`${key} doesn't lead there.`);
    };
    const picture = () =>
      page.locator("canvas.static").evaluate((element) => {
        // A short stand-in for the pixels, so that a failure stays readable.
        const url = (element as HTMLCanvasElement).toDataURL();
        return Array.from(url).reduce((sum, letter) => (sum * 31 + letter.charCodeAt(0)) >>> 0, 0);
      });
    await tabTo(board, "Tab");
    const before = await picture();
    await page.keyboard.press("PageDown");
    await expect.poll(picture).not.toBe(before);
    await page.keyboard.press("PageUp");
    await expect.poll(picture).toBe(before);
    await page.keyboard.press("Control+a");
    await page.keyboard.press("Delete");
    await page.keyboard.press("Control+Backspace");
    await page.keyboard.press("r");
    await tabTo(divider, "Tab");
    await tabTo(board, "Shift+Tab");
    await tabTo(page.getByRole("tab", { name: "Canvas" }), "Shift+Tab");

    // Dragging moves the view. It draws nothing.
    const box = await drawing(page).boundingBox();
    if (!box) throw new Error("No canvas.");
    const drag = async (from: number, to: number) => {
      await page.mouse.move(box.x + from, box.y + 200);
      await page.mouse.down();
      await page.mouse.move(box.x + to, box.y + 200, { steps: 4 });
      await page.mouse.up();
    };
    await expect(page.getByTestId("toolbar-rectangle")).toHaveCount(0);
    await drag(100, 160);
    await expect.poll(picture).not.toBe(before);
    await drag(160, 100);
    await expect.poll(picture).toBe(before);
    await board.evaluate((element) => {
      const data = new DataTransfer();
      const scene = { type: "excalidraw", version: 2, elements: [], appState: {} };
      data.items.add(new File([JSON.stringify(scene)], "other.excalidraw"));
      for (const type of ["dragover", "drop"])
        element.dispatchEvent(
          new DragEvent(type, { dataTransfer: data, bubbles: true, cancelable: true }),
        );
    });
    await page.waitForTimeout(500);
    expect(await picture()).toBe(before);

    await page.getByRole("button", { name: "Zoom in" }).click();
    await expect.poll(picture).not.toBe(before);
    await page.getByRole("button", { name: "Show all" }).click();
    await expect.poll(picture).toBe(before);
    await page.mouse.move(box.x + 100, box.y + 200);
    await page.keyboard.down("Control");
    await page.mouse.wheel(0, 100);
    await page.keyboard.up("Control");
    await expect.poll(picture).not.toBe(before);
    await page.getByRole("button", { name: "Show all" }).click();
    await expect.poll(picture).toBe(before);

    await page.getByTestId("main-menu-trigger").click();
    await expect(page.getByTestId("search-menu-button")).toBeVisible();
    await expect(page.getByTestId("clear-canvas-button")).toHaveCount(0);
    await expect(page.getByTestId("canvas-background-label")).toHaveCount(0);
    await page.screenshot({ path: `${SHOTS}/design-review-menu-${String(width)}.png` });
    await page.getByTestId("image-export-button").click();
    await page.getByRole("button", { name: "Export to PNG" }).click();
    await expect(page.locator("html")).toHaveAttribute("data-exported", /\.png$/);

    await page.waitForTimeout(1_500);
    expect(saved).toEqual([]);
  });
}

test("a review without shapes has no canvas to open", async ({ page }) => {
  const canvas = { elements: [shape("a", { isDeleted: true })] };
  await open(
    page,
    { "GET /design-prompts/clinic-reminders/review": review({ canvas }) },
    prompt({ status: "reviewed" }),
  );
  await expect(page.getByRole("region", { name: "Your notes" })).toBeVisible();
  await expect(page.getByRole("tab", { name: "Canvas" })).toHaveCount(0);
});

test("marks are saved and a failure is visible", async ({ page, log }) => {
  let refuse = true;
  const bodies: unknown[] = [];
  await open(
    page,
    {
      "PUT /design-prompts/clinic-reminders/review/marks": (route) => {
        if (refuse) return failure(500, "internal", "The disk is full.")(route);
        bodies.push(route.request().postDataJSON());
        return route.fulfill({ status: 204 });
      },
    },
    prompt({ status: "reviewed" }),
  );
  const first = page.getByRole("group", { name: "Explains point 1 with O(n) in mind" }).first();
  await first.getByRole("radio", { name: "Covered" }).check();
  await expect(page.getByRole("alert")).toContainText("Can't save your marks. The disk is full.");
  expectOnlyFailedRequests(log);
  refuse = false;
  await page.getByRole("alert").getByRole("button", { name: "Try again" }).click();
  await expect(page.getByRole("alert")).toHaveCount(0);
  await first.getByRole("radio", { name: "Covered" }).press("ArrowRight");
  await expect(page.getByText("1 of 12 marked: 0 covered, 1 partly, 0 missed")).toBeVisible();
  await expect
    .poll(() => bodies)
    .toEqual([{ "requirements-1": "covered" }, { "requirements-1": "partly" }]);
  await expect(page.getByText(/score|%/i)).toHaveCount(0);

  await page.getByRole("button", { name: "Start a new attempt" }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Start a new attempt" }).click();
  await expect(page.getByRole("textbox", { name: "Notes on Requirements" })).toHaveValue("");
});

const stream = (...events: [string, object][]) =>
  events.map(([name, data]) => `event: ${name}\ndata: ${JSON.stringify(data)}\n\n`).join("");

test("AI feedback is labelled, can fail and comes back after a reload", async ({ page, log }) => {
  const replies = [
    stream(["delta", { text: "Your notes" }], ["error", { code: "x", message: "It ran out." }]),
    stream(
      ["queued", { position: 1 }],
      ["delta", { text: "Your notes cover the **average**." }],
      ["done", { message_id: 2 }],
    ),
  ];
  let messages: Schemas["ChatMessage"][] = [];
  await open(
    page,
    {
      "GET /tutor/conversations/design/clinic-reminders": (route) =>
        route.fulfill({ json: messages }),
      "POST /design-prompts/clinic-reminders/review/feedback": (route) =>
        route.fulfill({ contentType: "text/event-stream", body: replies.shift() ?? "" }),
    },
    prompt({ status: "reviewed" }),
  );
  await page.getByRole("tab", { name: "AI feedback" }).click();
  await expect(page.getByText("Gemma 4 12B runs on this computer")).toBeVisible();
  await expect(page.getByText("It can't see the canvas, and it can be wrong.")).toBeVisible();
  await page.getByRole("button", { name: "Get AI feedback" }).click();
  await expect(page.getByRole("alert")).toHaveText("It ran out.");
  await page.getByRole("button", { name: "Ask again" }).click();
  await expect(page.getByText("Your notes cover the average.")).toBeVisible();
  await expect(page.getByRole("alert")).toHaveCount(0);
  await announced(page, "The feedback is ready.");
  await page.screenshot({ path: `${SHOTS}/design-feedback-1440.png` });
  await expectAccessible(page);

  messages = [
    { id: 1, role: "user", content: "Give me feedback on my notes.", created_at: NOW },
    { id: 2, role: "assistant", content: "Saved feedback.", created_at: NOW },
    { id: 3, role: "user", content: "Why?", created_at: NOW },
    { id: 4, role: "assistant", content: "Because.", created_at: NOW },
  ];
  await page.reload();
  await page.getByRole("tab", { name: "AI feedback" }).click();
  await expect(page.getByText("Saved feedback.")).toBeVisible();
  await expect(page.getByText(/^Feedback from /)).toBeVisible();
  expectOnlyFailedRequests(log);
});

test("without a model, the review says how to turn it on", async ({ page }) => {
  await open(
    page,
    { "GET /tutor/status": { state: "off", queue_length: 0 } },
    prompt({ status: "reviewed" }),
  );
  await page.getByRole("tab", { name: "AI feedback" }).click();
  await expect(page.getByText("The AI tutor is turned off.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Get AI feedback" })).toHaveCount(0);
  await page.screenshot({ path: `${SHOTS}/design-feedback-off-1440.png` });
});

test("the timer pauses, survives a reload and locks nothing", async ({ page }) => {
  await page.clock.install();
  await open(page);
  await page.getByRole("button", { name: "Start 45-minute timer" }).click();
  await page.clock.runFor(60_000);
  await expect(page.getByRole("button", { name: "Timer, 44:00 left" })).toBeVisible();
  await page.reload();
  await page.getByRole("button", { name: "Timer, 44:00 left" }).click();
  await page.getByRole("menuitem", { name: "Pause timer" }).click();
  await page.clock.runFor(60_000);
  await page.getByRole("button", { name: "Timer, paused" }).click();
  await page.getByRole("menuitem", { name: "Resume timer" }).click();
  await page.clock.fastForward(45 * 60_000);
  await expect(page.getByRole("button", { name: "Timer, Time is up" })).toBeVisible();
  await expect(page.getByRole("textbox", { name: "Notes on API" })).toBeEditable();
});

test("empty, missing and offline prompts explain themselves", async ({ page, log }) => {
  await answer(page, {
    "GET /design-prompts": [],
    "GET /design-prompts/nothing": failure(404, "not_found", "No prompt has that name."),
  });
  await page.goto(`${NO_BACKEND}/system-design`);
  await expect(page.getByText("No system design prompts are installed.")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/design-empty-1440.png` });
  await page.goto(`${NO_BACKEND}/system-design/nothing`);
  await expect(page.getByRole("alert")).toContainText("No prompt has that name.");
  await expectAccessible(page);
  await page.goto(`${NO_BACKEND}/system-design/offline`);
  await expect(page.getByText("This can't load while the backend is unreachable")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/design-offline-1440.png` });
  expectOnlyFailedRequests(log);
});
