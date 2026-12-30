import { createMemoryHistory } from "@tanstack/react-router";
import { configure, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { afterEach, expect, test } from "vitest";

import { App } from "./App";
import { server } from "./mocks/server";
import { createAppRouter } from "./shell/routes";

// The first test also loads the page chunks, which takes a while on a busy computer.
configure({ asyncUtilTimeout: 5000 });

const open = (path: string) => {
  const router = createAppRouter(createMemoryHistory({ initialEntries: [path] }));
  render(<App router={router} />);
  return router;
};

afterEach(() => {
  localStorage.clear();
});

test("the product name comes from the backend", async () => {
  server.use(
    http.get("*/api/v1/health", () =>
      HttpResponse.json({
        version: "1.2.3",
        product_name: "Renamed",
        sandbox: "unavailable",
        tutor: "off",
      }),
    ),
  );
  open("/about");
  expect(await screen.findByText("Renamed")).toBeVisible();
  expect(await screen.findByText("1.2.3")).toBeVisible();
  expect(screen.getByText("Unavailable")).toBeVisible();
  expect(document.title).toBe("About - Renamed");
  expect(screen.getByRole("heading", { name: "KodCode" })).toBeVisible();
});

test("explains that the backend is unreachable", async () => {
  server.use(http.get("*/api/v1/*", () => HttpResponse.error()));
  open("/learn");
  expect(await screen.findByText(/Can't reach the backend/)).toBeVisible();
  expect(await screen.findByText(/can't load while the backend is unreachable/)).toBeVisible();
});

test("shows the backend's reason for an error", async () => {
  server.use(
    http.get("*/api/v1/lessons", () =>
      HttpResponse.json(
        { code: "content_invalid", message: "A lesson file is damaged." },
        { status: 500 },
      ),
    ),
  );
  open("/learn");
  expect(await screen.findByRole("alert")).toHaveTextContent("A lesson file is damaged.");
});

test("treats an error page from a proxy as an unreachable backend", async () => {
  server.use(http.get("*/api/v1/lessons", () => new HttpResponse("Bad gateway", { status: 502 })));
  open("/learn");
  expect(await screen.findByRole("alert")).toHaveTextContent("backend is unreachable");
});

test("the tutor panel follows the page and stays open across pages", async () => {
  const requested: string[] = [];
  server.events.on("request:start", ({ request }) => {
    if (request.url.includes("/conversations/")) requested.push(new URL(request.url).pathname);
  });
  const router = open("/problems/shortest-return");
  await userEvent.click(await screen.findByRole("button", { name: "Tutor" }));
  const panel = screen.getByRole("complementary", { name: "Tutor" });
  expect(await within(panel).findByText(/The tutor can be wrong/)).toBeVisible();
  await router.navigate({ to: "/learn" });
  expect(await screen.findByRole("heading", { level: 1, name: "Learn" })).toBeVisible();
  expect(panel).toBeVisible();
  await within(panel).findByRole("list", { name: "Conversation" });
  expect(requested).toEqual([
    "/api/v1/tutor/conversations/problem/shortest-return",
    "/api/v1/tutor/conversations/app/app",
  ]);
  server.events.removeAllListeners();
});
