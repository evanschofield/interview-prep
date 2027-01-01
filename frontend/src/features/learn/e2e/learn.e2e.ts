import { readFileSync } from "node:fs";

import type { Page } from "@playwright/test";
import { expect } from "@playwright/test";

import type { Schemas } from "../../../api/client";
import {
  announced,
  answer,
  expectAccessible,
  expectNoSidewaysScroll,
  expectOnlyFailedRequests,
  failure,
  NO_BACKEND,
  PHONE,
  SHOTS,
  SIZES,
  test,
  type Answer,
} from "../../home/e2e/support";
import { VISUALIZATION_SLUGS } from "../visualizations/catalog";

const LESSON = "/learn/hash-tables";
const body = readFileSync("src/features/learn/e2e/hash-tables.md", "utf8").replace(
  /^---\r?\n[\s\S]*?\r?\n---\r?\n/,
  "",
);

/** The lessons of docs/reference/content-plan.md, with a part of them read. */
const lessons: Schemas["LessonSummary"][] = [
  ...readFileSync("../docs/reference/content-plan.md", "utf8").matchAll(
    /^\| `lesson-\d+` \| `([a-z0-9-]+)` \| `([a-z-]+)` \| (\d+) \|/gm,
  ),
].map(([, slug = "", section = "", order], index) => ({
  slug,
  title: (slug.charAt(0).toUpperCase() + slug.slice(1)).replaceAll("-", " "),
  section,
  order: Number(order),
  summary: "One or two sentences say what the lesson covers and what the reader can do afterwards.",
  minutes: 8 + (index % 9),
  completed: index < 7,
}));

const lesson = (change: Partial<Schemas["Lesson"]> = {}): Schemas["Lesson"] => ({
  slug: "hash-tables",
  title: "Hash tables",
  section: "data-structures",
  summary: "Store and find values by key.",
  minutes: 15,
  completed: false,
  body,
  visualization: "hash-collisions",
  self_check: [
    { question: "What does `%` do here?", answer: "It reduces the hash to a **bucket index**." },
    { question: "When does a table grow?", answer: "When the load factor passes a limit." },
  ],
  related_lessons: [{ slug: "arrays", title: "Arrays" }],
  related_problems: [{ slug: "shortest-return", title: "Shortest return" }],
  rapid_fire_topics: ["hash-tables"],
  previous: { slug: "strings", title: "Strings" },
  next: { slug: "linked-lists", title: "Linked lists" },
  ...change,
});

async function openLesson(page: Page, answers: Record<string, Answer> = {}) {
  await answer(page, { "GET /lessons": lessons, "GET /lessons/hash-tables": lesson(), ...answers });
  await page.goto(NO_BACKEND + LESSON);
  await expect(page.getByRole("heading", { level: 1, name: "Hash tables" })).toBeVisible();
}

for (const [width, height] of [...SIZES, PHONE]) {
  test(`Learn looks right at ${String(width)}px`, async ({ page }) => {
    const shot = (name: string) =>
      page.screenshot({ path: `${SHOTS}/${name}-${String(width)}.png` });
    await page.setViewportSize({ width, height });
    await openLesson(page);
    await expect(page.getByText("Step 1 of")).toBeVisible();
    await shot("lesson");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
    await page.getByRole("region", { name: "Hash collisions" }).scrollIntoViewIfNeeded();
    await shot("lesson-figure");
    await page.getByRole("region", { name: "Example program" }).scrollIntoViewIfNeeded();
    await expect(page.getByRole("button", { name: "Run", exact: true })).toBeInViewport({
      ratio: 1,
    });
    await shot("lesson-example");
    await page.getByText("What does % do here?").click();
    await page.getByRole("button", { name: "Mark as read" }).scrollIntoViewIfNeeded();
    await shot("lesson-end");
    await expectAccessible(page);

    await page.goto(`${NO_BACKEND}/learn`);
    await expect(page.getByRole("heading", { name: "Core computer science" })).toBeVisible();
    await shot("learn");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
  });
}

for (const slug of VISUALIZATION_SLUGS) {
  test(`the ${slug} figure`, async ({ page }) => {
    await page.setViewportSize({ width: 1024, height: 900 });
    await openLesson(page, {
      "GET /lessons/hash-tables": lesson({ visualization: slug, body: "Short." }),
    });
    const next = page.getByRole("button", { name: "Next", exact: true });
    await expect(next).toBeVisible();
    // The controls must stay where they are, so that the user can press the same button again.
    const start = await next.boundingBox();
    const total = Number(/of (\d+)/.exec(await page.getByText(/^Step 1 of/).innerText())?.[1]);
    for (let step = 1; step < total; step++) {
      await next.click();
      expect((await next.boundingBox())?.y, `step ${String(step + 1)}`).toBe(start?.y);
      if (step === Math.floor(total * 0.6))
        await page.screenshot({ path: `${SHOTS}/figure-${slug}-1024.png` });
    }
    await expect(next).toBeFocused();
    await expect(next).toBeDisabled();
    await expectAccessible(page);
    await page.setViewportSize({ width: 390, height: 844 });
    await expectNoSidewaysScroll(page);
    await page.screenshot({ path: `${SHOTS}/figure-${slug}-390.png` });
  });
}

test("a figure plays, pauses and follows the keyboard", async ({ page }) => {
  await openLesson(page);
  await page.getByRole("combobox", { name: "Speed" }).click();
  await page.getByRole("option", { name: "Fast" }).click();
  await page.getByRole("button", { name: "Play", exact: true }).click();
  await expect(page.getByText("Step 3 of")).toBeVisible();
  await page.getByRole("button", { name: "Pause" }).click();
  const paused = await page.getByText(/^Step \d+ of/).innerText();
  await page.waitForTimeout(1_200);
  await expect(page.getByText(paused)).toBeVisible();

  await page.keyboard.press("Home");
  await expect(page.getByText("Step 1 of")).toBeVisible();
  await page.keyboard.press("ArrowRight");
  await expect(page.getByText("Step 2 of")).toBeVisible();
  await page.keyboard.press("ArrowLeft");
  await expect(page.getByText("Step 1 of")).toBeVisible();
  await page.getByRole("slider", { name: "Step" }).press("ArrowRight");
  await expect(page.getByText("Step 2 of")).toBeVisible();
  await page.getByRole("button", { name: "Play", exact: true }).press("End");
  await expect(page.getByRole("button", { name: "Play again" })).toBeFocused();
  await page.getByText("All steps as text").click();
  await expect(page.getByRole("listitem").filter({ hasText: "matches after 3" })).toBeVisible();

  await page.getByRole("combobox", { name: "Example" }).click();
  await page.getByRole("option", { name: "Open addressing with linear probing" }).click();
  await expect(page.getByText("Step 1 of")).toBeVisible();
  await expect(page.getByRole("img", { name: /^Slots: empty/ })).toBeVisible();
});

test("nothing moves until the user plays, and steps change without motion", async ({ page }) => {
  await page.emulateMedia({ reducedMotion: "reduce" });
  await openLesson(page);
  await expect(page.getByText("Step 1 of")).toBeVisible();
  await page.waitForTimeout(2_500);
  await expect(page.getByText("Step 1 of")).toBeVisible();
  await page.getByRole("button", { name: "Next", exact: true }).click();
  const box = page.getByRole("img", { name: /^Buckets/ }).getByText("10");
  await expect(box).toBeVisible();
  expect(await box.evaluate((element) => element.getAnimations().length)).toBe(0);
});

test("an unknown figure doesn't break the lesson", async ({ page }) => {
  await openLesson(page, { "GET /lessons/hash-tables": lesson({ visualization: "from-2030" }) });
  await expect(page.getByRole("region", { name: "Example program" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Play", exact: true })).toHaveCount(0);
  await expect(page.getByText("Loading the figure")).toHaveCount(0);
});

test("an example runs, can be changed and reset", async ({ page }) => {
  await openLesson(page, {
    "POST /snippets/run": (route) => {
      const { language, code } = route.request().postDataJSON() as Schemas["CodeRequest"];
      const failed = code.includes("oops");
      return route.fulfill({
        json: {
          status: failed ? "runtime_error" : "ok",
          stdout: failed ? "" : `${language}\n`,
          stderr: failed ? "NameError: name 'oops' is not defined" : "",
          time_ms: 12.4,
        } satisfies Schemas["SnippetResult"],
      });
    },
  });
  const example = page.getByRole("region", { name: "Example program" });
  await example.getByRole("button", { name: "Run" }).click();
  await expect(example.getByText("The program finished in 12 ms.")).toBeVisible();
  await expect(example.locator("pre").last()).toHaveText("python\n");
  await announced(page, "The program finished in 12 ms. python");
  await page.screenshot({ path: `${SHOTS}/example-result-1440.png` });

  await example.getByRole("button", { name: "Edit" }).click();
  const editor = example.getByRole("textbox", { name: /^Code editor/ });
  await editor.click();
  await page.keyboard.press("Control+Home");
  await page.keyboard.type("oops\n");
  await expect(example.getByText("The code has changed since.")).toBeVisible();
  await page.keyboard.press("Control+Enter");
  await expect(example.getByText("The program stopped with an error.")).toBeVisible();
  await expect(example.getByText("NameError")).toBeVisible();
  await expect(editor).toContainText("oops");
  await example.scrollIntoViewIfNeeded();
  await page.screenshot({ path: `${SHOTS}/example-edit-1440.png` });
  await expectAccessible(page);
  await example.getByRole("button", { name: "Reset" }).click();
  await expect(editor).not.toContainText("oops");
  await expect(example.getByRole("button", { name: "Reset" })).toHaveCount(0);

  // The button that had focus is gone, but the shortcut still works.
  await page.keyboard.press("Control+Enter");
  await expect(example.getByText("The program finished in 12 ms.")).toBeVisible();
  await expect(editor).toBeFocused();
  await page.keyboard.press("Control+Home");
  await page.keyboard.type("oops");
  await example.getByRole("button", { name: "Edit" }).click();
  await example.getByRole("button", { name: "Reset" }).click();
  await expect(example.getByRole("button", { name: "Run" })).toBeFocused();
  // The editor loads after this button is pressed. The shortcut doesn't wait for it.
  await example.getByRole("button", { name: "Edit" }).press("Enter");
  const request = page.waitForRequest("**/api/v1/snippets/run");
  await page.keyboard.press("Control+Enter");
  await request;

  await example.getByRole("tab", { name: "Java" }).click();
  await expect(example.getByText("public class Main")).toBeVisible();
  await expect(example.getByText("This was the Python program.")).toBeVisible();
  await page.reload();
  await expect(example.getByRole("tab", { name: "Java" })).toHaveAttribute("aria-selected", "true");
});

test("says why an example can't run", async ({ page, log }) => {
  await openLesson(page, {
    "POST /snippets/run": failure(503, "sandbox_unavailable", "The sandbox isn't running."),
  });
  const example = page.getByRole("region", { name: "Example program" });
  await example.getByRole("button", { name: "Run" }).click();
  await expect(example.getByRole("alert")).toContainText("The sandbox isn't running.");
  await page.screenshot({ path: `${SHOTS}/example-error-1440.png` });
  expectOnlyFailedRequests(log);
});

test("contents, search anchors and neighbors lead to the right place", async ({ page }) => {
  await openLesson(page, {
    "GET /lessons/hash-tables": lesson({ body: `${body}\n\n## Complexity\n\nAgain.` }),
    "GET /lessons/linked-lists": lesson({ slug: "linked-lists", title: "Linked lists" }),
  });
  const contents = page.getByRole("navigation", { name: "On this page" });
  await contents.getByRole("link", { name: "Common mistakes" }).click();
  await expect(page.getByRole("heading", { name: "Common mistakes" })).toBeInViewport();
  await expect(page).toHaveURL(/#common-mistakes$/);
  // The second heading with this name is in another piece of the text.
  await page.goto(`${NO_BACKEND}${LESSON}#complexity-1`);
  await page.reload();
  await expect(page.getByRole("heading", { name: "Complexity" }).last()).toBeInViewport();

  await page.getByRole("link", { name: "Next Linked lists" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Linked lists" })).toBeInViewport();
  const nav = page.getByRole("navigation", { name: "Lessons", exact: true });
  await expect(nav.getByRole("link", { name: "Linked lists" })).toHaveAttribute(
    "aria-current",
    "page",
  );
});

test("a link to a section stays in place when the figure loads late", async ({ page }) => {
  await answer(page, {
    "GET /lessons": lessons,
    "GET /lessons/hash-tables": lesson({ body: `${body}\n\n## Complexity\n\nAgain.` }),
  });
  await page.route(/\/learn\/visualizations\/index/, async (route) => {
    await new Promise((resolve) => setTimeout(resolve, 1000));
    await route.continue();
  });
  await page.goto(`${NO_BACKEND}${LESSON}#complexity-1`);
  await expect(page.getByRole("region", { name: "Hash collisions" })).toBeAttached();
  await expect(page.getByRole("heading", { name: "Complexity" }).last()).toBeInViewport();
  // Only the main area scrolls. If the document could scroll too, the page would slide under its own frame.
  const spare = await page.evaluate(
    () => document.documentElement.scrollHeight - document.documentElement.clientHeight,
  );
  expect(spare).toBe(0);
});

test("a lesson can be marked as read", async ({ page, log }) => {
  let refuse = true;
  await openLesson(page, {
    "PUT /lessons/hash-tables/completion": (route) =>
      refuse
        ? failure(500, "internal", "The disk is full.")(route)
        : route.fulfill({ status: 204 }),
  });
  await page.getByRole("button", { name: "Mark as read" }).click();
  await expect(page.getByText("Can't save that you read this lesson.").first()).toBeVisible();
  expectOnlyFailedRequests(log);
  refuse = false;
  await page.getByRole("button", { name: "Mark as read" }).click();
  await expect(page.getByRole("button", { name: "Mark as unread" })).toBeVisible();
  const nav = page.getByRole("navigation", { name: "Lessons", exact: true });
  await expect(nav.getByRole("link", { name: "Hash tables , read" })).toBeVisible();
});

test("selected lesson text goes to the tutor", async ({ page }) => {
  await page.goto(LESSON);
  await page.getByText("A hash function turns the key into an integer.").first().selectText();
  await page.getByRole("button", { name: "Ask about this" }).click();
  await expect(page.getByRole("complementary", { name: "Tutor" })).toContainText(
    "turns the key into an integer",
  );
});

test("empty, missing and offline lessons explain themselves", async ({ page, log }) => {
  await answer(page, {
    "GET /lessons": [],
    "GET /lessons/nothing": failure(404, "not_found", "No lesson has that name."),
  });
  await page.goto(`${NO_BACKEND}/learn`);
  await expect(page.getByText("No lessons are installed.")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/learn-empty-1440.png` });
  await page.goto(`${NO_BACKEND}/learn/nothing`);
  await expect(page.getByRole("alert")).toContainText("No lesson has that name.");
  await expect(page.getByRole("link", { name: "Go to Learn" })).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/lesson-missing-1440.png` });
  await expectAccessible(page);
  await page.goto(`${NO_BACKEND}/learn/offline`);
  await expect(page.getByText("This can't load while the backend is unreachable")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/lesson-offline-1440.png` });
  await expectAccessible(page);
  expectOnlyFailedRequests(log);
});
