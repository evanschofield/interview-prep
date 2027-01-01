import { expect, type Page } from "@playwright/test";

import type { Schemas } from "../../../api/client";
import {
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

type Item = Schemas["RapidFireItem"];
const base = { topic: "hash-tables", difficulty: "medium" } as const;
const QUESTIONS: { item: Item; answer: string; right?: number }[] = [
  {
    item: {
      ...base,
      item_id: 1,
      format: "multiple_choice",
      prompt: `What does this print?\n\n\`\`\`python\nseen = {}\nfor word in ["tea", "milk", "tea"]:\n    seen[word] = seen.get(word, 0) + 1  # ${"long ".repeat(12)}\nprint(seen["tea"])\n\`\`\``,
      options: ["`1`", "`2`", "A `KeyError`", "Nothing"],
    },
    answer: "`2`",
    right: 1,
  },
  {
    item: {
      ...base,
      item_id: 2,
      format: "true_false",
      prompt: "Equal hash values mean equal keys. Give a reason.",
      options: ["True", "False"],
    },
    answer: "False",
    right: 1,
  },
  {
    item: {
      ...base,
      item_id: 3,
      format: "complexity",
      topic: "sorting",
      prompt: "How long does merge sort take?",
      options: ["`O(n)`", "`O(n log n)`", "`O(n^2)`", "`O(log n)`"],
    },
    answer: "`O(n log n)`",
    right: 1,
  },
  {
    item: {
      ...base,
      item_id: 4,
      format: "which_structure",
      prompt: "You need the smallest item again and again. Which structure fits best?",
      options: ["A heap", "A stack", "A queue", "A hash table"],
    },
    answer: "A heap",
    right: 0,
  },
  {
    item: { ...base, item_id: 5, format: "flashcard", prompt: "What is a load factor?" },
    answer: "The number of entries divided by the number of **buckets**.",
  },
];

/** Serves the questions in order. Like the backend, it has no answer in a question. */
async function open(page: Page, answers: Record<string, Answer> = {}, hash = "") {
  const log: { next: unknown[]; answers: unknown[] } = { next: [], answers: [] };
  await answer(page, {
    "GET /rapid-fire/topics": [
      { topic: "hash-tables", total: 40, due: 3 },
      { topic: "sorting", total: 25, due: 0 },
      { topic: "api-design", total: 12, due: 1 },
    ],
    "POST /rapid-fire/next": (route) => {
      const question = QUESTIONS[log.next.length];
      log.next.push(route.request().postDataJSON());
      return question
        ? route.fulfill({ json: question.item })
        : failure(404, "no_questions", "No questions match.")(route);
    },
    ...Object.fromEntries(
      QUESTIONS.map(({ item, answer: text, right }) => [
        `POST /rapid-fire/items/${String(item.item_id)}/answer`,
        ((route) => {
          const body = route.request().postDataJSON() as {
            option?: number;
            self_correct?: boolean;
          };
          log.answers.push(body);
          return route.fulfill({
            json: {
              correct: body.self_correct ?? (right === undefined ? null : body.option === right),
              answer: text,
              ...(right === undefined ? {} : { correct_option: right }),
              explanation: "The *load factor* stays below a limit, so `get` is fast.",
              lesson_slug: "hash-tables",
            },
          });
        }) satisfies Answer,
      ]),
    ),
    ...answers,
  });
  await page.goto(`${NO_BACKEND}/rapid-fire${hash}`);
  await expect(page.getByRole("button", { name: "Start" })).toBeVisible();
  return log;
}

for (const [width, height] of [...SIZES, PHONE]) {
  test(`rapid fire looks right at ${String(width)}px`, async ({ page }) => {
    const shot = (name: string) =>
      page.screenshot({ path: `${SHOTS}/${name}-${String(width)}.png` });
    await page.setViewportSize({ width, height });
    await open(page);
    await shot("rapid-setup");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
    await page.getByRole("button", { name: "Start" }).click();
    await expect(page.getByRole("button", { name: "A KeyError" })).toBeVisible();
    await shot("rapid-question");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
    await page.getByRole("button", { name: "1", exact: true }).click();
    await expect(page.getByText("Not right", { exact: true })).toBeVisible();
    await shot("rapid-answer");
    await expectAccessible(page);
    await page.getByRole("button", { name: "End session" }).click();
    await expect(page.getByRole("heading", { name: "Missed questions" })).toBeVisible();
    await shot("rapid-summary");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
  });
}

test("a key works as soon as the question is on screen", async ({ page }) => {
  await open(page);
  // An observer runs right after the page has changed, before anything that React does later.
  await page.evaluate(() => {
    const observer = new MutationObserver(() => {
      if (!document.body.innerText.includes("What does this print?")) return;
      observer.disconnect();
      document.body.dispatchEvent(new KeyboardEvent("keydown", { key: "2", bubbles: true }));
    });
    observer.observe(document.body, { childList: true, subtree: true });
  });
  await page.getByRole("button", { name: "Start" }).click();
  await expect(page.getByText("Your answer, right")).toBeVisible();
});

test("a whole session works with the keyboard alone", async ({ page, log }) => {
  const sent = await open(page);
  // From the address bar into the page.
  await page.getByRole("main").focus();
  await page.keyboard.press("Tab");
  await expect(page.getByRole("combobox", { name: "Length" })).toBeFocused();
  await page.keyboard.press("Enter");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("Enter");
  await expect(page.getByRole("combobox", { name: "Length" })).toHaveText("5 minutes");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Space");
  await expect(page.getByRole("checkbox", { name: "Medium" })).toBeChecked();
  await page.getByRole("button", { name: "Start" }).focus();
  await page.keyboard.press("Enter");

  // Multiple choice
  await expect(page.getByText("What does this print?")).toBeVisible();
  await expect(page.getByText("Right answer")).toHaveCount(0);
  await page.keyboard.press("2");
  await expect(page.getByText("Your answer, right")).toBeVisible();
  const next = page.getByRole("button", { name: "Next question" });
  await expect(next).toBeFocused();
  await page.keyboard.press("Enter");

  // True or false, with a reason that turns out to be wrong
  await expect(page.getByText("Equal hash values")).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(page.getByRole("textbox", { name: "Your reason (optional)" })).toBeFocused();
  await page.keyboard.type("1 of 2 keys");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(page.getByText("1 of 2 keys")).toBeVisible();
  await expect(next).toBeFocused();
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(page.getByText("Not right", { exact: true })).toBeVisible();
  await next.focus();
  await page.keyboard.press("Enter");

  // Complexity and structure
  await expect(page.getByText("How long does merge sort take?")).toBeVisible();
  await page.keyboard.press("1");
  await expect(page.getByText("Right answer")).toBeVisible();
  await expect(next).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "A heap" })).toBeVisible();
  await page.keyboard.press("1");
  await expect(next).toBeFocused();
  await page.keyboard.press("Enter");

  // Flashcard
  await expect(page.getByText("What is a load factor?")).toBeVisible();
  await expect(page.getByText("divided by")).toHaveCount(0);
  await page.screenshot({ path: `${SHOTS}/rapid-flashcard-1440.png` });
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "I knew it" })).toBeFocused();
  await page.screenshot({ path: `${SHOTS}/rapid-flashcard-answer-1440.png` });
  await expectAccessible(page);
  await page.keyboard.press("2");
  await expect(next).toBeFocused();
  await page.keyboard.press("Enter");

  await expect(page.getByRole("heading", { name: "Summary" })).toBeFocused();
  await expect(page.getByText("There are no more questions for these filters.")).toBeVisible();
  await expect(page.getByText("2 of 5 right.")).toBeVisible();
  await expect(page.getByRole("link", { name: "Read the lesson" })).toHaveCount(3);
  await page.screenshot({ path: `${SHOTS}/rapid-summary-full-1440.png` });

  expect(sent.answers).toEqual([
    { option: 1 },
    { option: 1, reason: "1 of 2 keys" },
    { self_correct: false },
    { option: 0 },
    { option: 0 },
    {},
    { self_correct: false },
  ]);
  const requests = sent.next as { session_id: string; difficulties?: string[] }[];
  expect(new Set(requests.map(({ session_id }) => session_id)).size).toBe(1);
  expect(requests[0]).toMatchObject({ difficulties: ["medium"], due_only: false });
  expect(requests[0]).not.toHaveProperty("topics");
  expectOnlyFailedRequests(log);
});

test("a timed session ends after the question that is open", async ({ page }) => {
  await page.clock.install();
  await open(page);
  await page.getByRole("combobox", { name: "Length" }).click();
  await page.getByRole("option", { name: "5 minutes", exact: true }).click();
  await page.getByRole("button", { name: "Start" }).click();
  await expect(page.getByText("What does this print?")).toBeVisible();
  await page.clock.runFor(60_000);
  await expect(page.getByText("4:00")).toBeVisible();
  await page.clock.runFor(240_000);
  await expect(page.getByText("Time is up")).toBeVisible();
  await page.keyboard.press("2");
  await page.getByRole("button", { name: "Show the summary" }).click();
  await expect(page.getByText("The time is up.")).toBeVisible();
  await expect(page.getByText("1 of 1 right.")).toBeVisible();
});

test("a session goes on after its lesson, and asks the tutor about the question", async ({
  page,
  log,
}) => {
  const pages: string[] = [];
  page.on("request", (request) => {
    const match = /conversations\/(.*)$/.exec(request.url());
    if (match?.[1]) pages.push(match[1]);
  });
  await open(page, {
    "GET /tutor/conversations/rapid_fire/1": [],
    "GET /tutor/conversations/lesson/hash-tables": [],
    "GET /lessons": [],
    "GET /lessons/hash-tables": {
      slug: "hash-tables",
      title: "Hash tables",
      section: "data-structures",
      summary: "",
      minutes: 1,
      completed: false,
      body: "Text.",
      self_check: [],
      related_lessons: [],
      related_problems: [],
      rapid_fire_topics: ["sorting"],
    } satisfies Schemas["Lesson"],
  });
  await page.getByRole("button", { name: "Start" }).click();
  await page.getByRole("button", { name: "Tutor" }).click();
  await expect.poll(() => pages).toContain("rapid_fire/1");
  await page.getByRole("button", { name: "2", exact: true }).click();
  await page.getByRole("link", { name: "Read the lesson" }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Hash tables" })).toBeVisible();
  await page.goBack();
  await expect(page.getByText("Your answer, right")).toBeVisible();
  await expect(page.getByText("1 of 1 right")).toBeVisible();
  await page.getByRole("button", { name: "End session" }).click();
  await page.getByRole("button", { name: "Choose topics" }).click();

  await page.goto(`${NO_BACKEND}/learn/hash-tables`);
  await page.getByRole("link", { name: "Sorting" }).click();
  await expect(page.getByRole("checkbox", { name: "Sorting" })).toBeChecked();
  expectOnlyFailedRequests(log); // The tutor's conversations on the other pages
});

test("reviews only: from Home, and when nothing is due", async ({ page }) => {
  await open(page, {}, "#due");
  await expect(page.getByRole("checkbox", { name: "Only reviews (4 due)" })).toBeChecked();
  await page.getByRole("checkbox", { name: "Sorting" }).click();
  await expect(page.getByText("Nothing is due in these topics.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Start" })).toBeDisabled();
  await page.getByRole("checkbox", { name: "API design" }).click();
  await expect(page.getByRole("button", { name: "Start" })).toBeEnabled();
});

test("a failed answer can be sent again", async ({ page, log }) => {
  let refuse = true;
  await open(page, {
    "POST /rapid-fire/items/1/answer": (route) => {
      if (refuse) return route.fulfill({ status: 502, body: "" });
      return route.fulfill({
        json: {
          correct: true,
          correct_option: 1,
          answer: "2",
          explanation: "Yes.",
          lesson_slug: "x",
        },
      });
    },
  });
  await page.getByRole("button", { name: "Start" }).click();
  await page.getByRole("button", { name: "2", exact: true }).click();
  await expect(page.getByRole("alert").getByRole("button", { name: "Try again" })).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/rapid-error-1440.png` });
  refuse = false;
  await page.getByRole("alert").getByRole("button", { name: "Try again" }).click();
  await expect(page.getByText("Your answer, right")).toBeVisible();
  await expect(page.getByRole("alert")).toHaveCount(0);
  expectOnlyFailedRequests(log);
});

test("says when no questions are installed", async ({ page }) => {
  await answer(page, { "GET /rapid-fire/topics": [] });
  await page.goto(`${NO_BACKEND}/rapid-fire`);
  await expect(page.getByText("No rapid fire questions are installed.")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/rapid-empty-1440.png` });
});
