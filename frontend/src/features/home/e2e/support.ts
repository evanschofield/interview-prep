import { AxeBuilder } from "@axe-core/playwright";
import { expect, test as base, type Page, type Route } from "@playwright/test";

import type { Schemas } from "../../../api/client";
import * as fx from "../../../mocks/fixtures";

/** Where the screenshots of the study pages go. Git ignores the folder. */
export const SHOTS = "../test-results/study-ui";
/** This server has no backend, so tests can answer its requests themselves. */
export const NO_BACKEND = "http://127.0.0.1:5175";

export const SIZES = [
  [1440, 900],
  [1024, 768],
] as const;
export const PHONE = [390, 844] as const;

/** Every test fails on a console warning or error, and on a request to another host. */
export const test = base.extend<{ log: string[] }>({
  log: [
    async ({ page }, use) => {
      const log: string[] = [];
      page.on("console", (message) => {
        if (!["error", "warning"].includes(message.type())) return;
        // Excalidraw registers an old event that Chrome no longer sends. It has no effect on the canvas.
        if (message.text().includes("unload is not allowed in this document")) return;
        log.push(message.text());
      });
      page.on("pageerror", (error) => log.push(error.message));
      page.on("request", (request) => {
        const { protocol, hostname } = new URL(request.url());
        if (/^(https?|wss?):$/.test(protocol) && hostname !== "127.0.0.1")
          log.push(`Request to ${hostname}`);
      });
      await use(log);
      expect(log).toEqual([]);
    },
    { auto: true },
  ],
});

/** Forgets the lines that the browser itself logs for a failed request. */
export function expectOnlyFailedRequests(log: string[]) {
  expect(log.filter((line) => !line.includes("Failed to load resource"))).toEqual([]);
  log.length = 0;
}

export async function expectAccessible(
  page: Page,
  { popup = false, exclude }: { popup?: boolean; exclude?: string } = {},
) {
  const axe = new AxeBuilder({ page })
    // Open menus and lists render outside the landmarks.
    .disableRules(popup ? ["region"] : []);
  if (exclude) axe.exclude(exclude);
  const { violations } = await axe.analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" | ")}`)).toEqual([]);
}

export async function expectNoSidewaysScroll(page: Page) {
  const wide = await page.evaluate(() =>
    [document.documentElement, document.querySelector("main")]
      .filter((e) => e && e.scrollWidth > e.clientWidth)
      .map((e) => e?.tagName),
  );
  expect(wide).toEqual([]);
}

export const announced = (page: Page, message: string | RegExp) =>
  expect(page.locator("[aria-live=polite]").filter({ hasText: message }).first()).toBeAttached();

/** Answers one request. The key of the answer is the method and path, such as `GET /home`. */
export type Answer = object | ((route: Route) => Promise<void> | void);

/** An error response of the API. */
export const failure =
  (status: number, code: string, message: string) =>
  (route: Route): Promise<void> =>
    route.fulfill({ status, json: { code, message } satisfies Schemas["Error"] });

/** Plays the backend for the server without one. Requests without an answer get the answer of a stopped backend. */
export async function answer(page: Page, answers: Record<string, Answer>) {
  const all: Record<string, Answer> = {
    "GET /health": fx.health,
    "GET /settings": fx.settings,
    "GET /tutor/status": { state: "ready", model_name: "Gemma 4 12B", queue_length: 0 },
    ...answers,
  };
  await page.route("**/api/v1/**", (route) => {
    const request = route.request();
    const path = new URL(request.url()).pathname.replace("/api/v1", "");
    const found = all[`${request.method()} ${path}`];
    if (!found) return route.fulfill({ status: 502, body: "" });
    return typeof found === "function"
      ? (found as (route: Route) => Promise<void>)(route)
      : route.fulfill({ json: found });
  });
}
