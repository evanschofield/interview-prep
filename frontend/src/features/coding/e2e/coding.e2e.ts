import { AxeBuilder } from "@axe-core/playwright";
import { expect, test as base, type Locator, type Page } from "@playwright/test";

const SHOTS = "../test-results/coding-ui";
/** This server has no backend, so tests can answer its requests themselves. */
const NO_BACKEND = "http://127.0.0.1:5175";
const PROBLEM = "/problems/shortest-return";

// Every test fails on any console warning or error, except those that a test expects.
const test = base.extend<{ log: string[] }>({
  log: [
    async ({ page }, use) => {
      const log: string[] = [];
      page.on("console", (message) => {
        if (["error", "warning"].includes(message.type())) log.push(message.text());
      });
      page.on("pageerror", (error) => log.push(error.message));
      await use(log);
      expect(log).toEqual([]);
    },
    { auto: true },
  ],
});

/** Forgets the lines that the browser itself logs for a failed request. */
function expectOnlyFailedRequests(log: string[]) {
  expect(log.filter((line) => !line.includes("Failed to load resource"))).toEqual([]);
  log.length = 0;
}

async function expectAccessible(page: Page, { popup = false } = {}) {
  const { violations } = await new AxeBuilder({ page })
    // Open menus and lists render outside the landmarks.
    .disableRules(popup ? ["region"] : [])
    .analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" | ")}`)).toEqual([]);
}

const code = (page: Page) => page.getByRole("textbox", { name: /^Code editor/ });
const tab = (page: Page, name: string) => page.getByRole("tab", { name, exact: true });
const marks = (scope: Page | Locator) => scope.locator(".cm-content .tutor-mark");

/** All code, including lines that the editor doesn't draw. */
const text = async (page: Page) =>
  (await code(page).locator(".cm-line").allInnerTexts()).join("\n");

async function open(page: Page, path = PROBLEM) {
  await page.goto(path);
  await expect(code(page)).toBeVisible();
  // The grammar arrives after the editor.
  await expect(page.locator(".cm-content .tok-keyword").first()).toBeVisible();
}

/** Adds a line at the end of the starter code, where the cursor is already indented. */
async function write(page: Page, line: string) {
  await code(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type(line);
}

async function choose(page: Page, label: string, option: string) {
  await page.getByRole("combobox", { name: label }).click();
  await page.getByRole("option", { name: option, exact: true }).click();
}

async function editorOption(page: Page, name: string) {
  await page.getByRole("button", { name: "Editor options" }).click();
  await page.getByRole("menuitem", { name }).click();
}

const announced = (page: Page, message: string | RegExp) =>
  expect(page.locator("[aria-live=polite]").filter({ hasText: message }).first()).toBeAttached();

test.describe("problem list", () => {
  test("shows Core first and labels the community bank", async ({ page }) => {
    await page.goto("/problems");
    await expect(page.getByText("3 of 3 problems")).toBeVisible();
    await expect(page.getByRole("combobox", { name: "Bank" })).toHaveText("Core");
    await expect(
      page.getByRole("cell", { name: "Class design, Arrays and hashing" }),
    ).toBeVisible();
    await expect(page.getByRole("row", { name: /Seat holds/ })).toContainText("Solutions viewed");
    await choose(page, "Bank", "Both banks");
    await expect(page).toHaveURL("/problems?bank=all");
    await expect(page.getByRole("row", { name: /Count stair routes/ })).toContainText(
      "Community bank",
    );
    await expect(page.getByText("1-D dynamic programming, Math and geometry")).toBeVisible();
    await expectAccessible(page);
    await choose(page, "Topic", "Sliding window");
    await expect(page).toHaveURL("/problems?bank=all&topic=sliding-window");
    await expect(page.getByText("1 of 5 problems")).toBeVisible();
    await page.reload();
    await expect(page.getByText("1 of 5 problems")).toBeVisible();
    await page.getByRole("link", { name: "Longest steady run" }).click();
    await expect(page.getByRole("heading", { level: 1 })).toHaveText("Longest steady run");
    await page.goBack();
    await expect(page.getByText("1 of 5 problems")).toBeVisible();
  });

  test("typing in the middle of a search keeps the cursor", async ({ page }) => {
    await page.goto("/problems");
    const field = page.getByRole("searchbox", { name: "Title" });
    await field.pressSequentially("sholds");
    await field.press("Home");
    await field.press("ArrowRight");
    await field.pressSequentially("eat ");
    await expect(field).toHaveValue("seat holds");
    await expect(page.getByText("1 of 3 problems")).toBeVisible();
    await expect(page).toHaveURL(/q=seat(\+|%20)holds/);
  });

  test("filters 1,300 problems in less than 50 ms", { tag: "@speed" }, async ({ page }) => {
    const topics = ["trees", "dp-1d", "math-geometry", "arrays-hashing"];
    const problems = Array.from({ length: 1300 }, (_, i) => ({
      slug: `problem-${String(i)}`,
      title: `Problem number ${String(i)}`,
      difficulty: ["easy", "medium", "hard"][i % 3],
      topics: [topics[i % 4], topics[(i + 1) % 4]],
      bank: i % 9 ? "community" : "core",
      status: ["not_started", "attempted", "solved"][i % 5] ?? "not_started",
      solutions_viewed: i % 7 === 0,
    }));
    await page.route("**/api/v1/**", (route) =>
      route.request().url().endsWith("/problems")
        ? route.fulfill({ json: problems })
        : route.fulfill({
            json: {
              version: "1",
              product_name: "Interview prep",
              sandbox: "ready",
              tutor: "ready",
            },
          }),
    );
    await page.goto(`${NO_BACKEND}/problems?bank=all`);
    await expect(page.getByText("1300 of 1300 problems")).toBeVisible();
    await page.screenshot({ path: `${SHOTS}/list-1300-1440.png` });
    const times = await page.evaluate(async () => {
      const input = document.querySelector<HTMLInputElement>("input[type=search]");
      const status = document.querySelector("main p[role=status]");
      // React only notices a value that is set without its own property.
      const property = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value");
      if (!input || !status || !property) throw new Error("The list isn't ready.");
      const results: number[] = [];
      for (const value of ["1", "12", "123", "", "9", "98"]) {
        const before = status.textContent;
        const changed = new Promise<void>((resolve) => {
          const observer = new MutationObserver(() => {
            if (status.textContent === before) return;
            observer.disconnect();
            resolve();
          });
          observer.observe(status, { childList: true, characterData: true, subtree: true });
        });
        const start = performance.now();
        property.set?.call(input, value);
        input.dispatchEvent(new Event("input", { bubbles: true }));
        await changed;
        results.push(performance.now() - start);
        await new Promise((resolve) => requestAnimationFrame(resolve));
      }
      return results.sort((a, b) => a - b);
    });
    console.log(`Filtering took ${times.map((time) => time.toFixed(1)).join(", ")} ms`);
    // The fastest step, because this is a development build that shares the computer with other tests.
    expect(times[0]).toBeLessThan(50);
  });
});

for (const [width, height] of [
  [1440, 900],
  [1024, 768],
] as const) {
  test(`looks right at ${String(width)}px`, async ({ page }) => {
    const shot = (name: string) =>
      page.screenshot({ path: `${SHOTS}/${name}-${String(width)}.png` });
    await page.setViewportSize({ width, height });
    await page.goto("/problems?bank=all");
    await expect(page.getByText("5 of 5 problems")).toBeVisible();
    await shot("list");
    await open(page);
    await shot("problem");
    await expectAccessible(page);
    await write(page, "seen = {}\nreturn -1  # mock:wrong_answer");
    await page.keyboard.press("Control+Enter");
    await expect(page.getByText("3 of 15 tests failed.").first()).toBeVisible();
    await shot("wrong-answer");
    await page.getByRole("button", { name: "Help Me" }).click();
    await expect(page.getByText("Hint level 1 of 5").first()).toBeVisible();
    await shot("hint");
    await expectAccessible(page);

    await page.getByRole("button", { name: "Tutor", exact: true }).click();
    await expect(page.getByRole("complementary", { name: "Tutor" })).toBeVisible();
    await expect(page.locator("#tutor-panel p").first()).toBeVisible();
    await shot("hint-tutor");
    await expectAccessible(page);
    const editor = await page.locator(".cm-editor").boundingBox();
    const tutor = await page.locator("#tutor-panel").boundingBox();
    if (!editor || !tutor) throw new Error("The editor or the tutor has no box.");
    expect(editor.x + editor.width).toBeLessThanOrEqual(tutor.x);
    expect(editor.width).toBeGreaterThan(350);
    for (const element of ["html", "main"])
      expect(await page.locator(element).evaluate((e) => e.scrollWidth - e.clientWidth)).toBe(0);
    await page.goto("/problems?bank=all");
    await expect(page.getByText("5 of 5 problems")).toBeVisible();
    await shot("list-tutor");
  });
}

test("Run checks the sample tests and custom inputs", async ({ page }) => {
  await open(page);
  await page.getByRole("button", { name: "Add custom input" }).click();
  const field = page.getByRole("textbox", { name: "plates (list of strings)" });
  await expect(field).toBeFocused();
  await field.fill("['A']");
  await page.keyboard.press("Control+'");
  await expect(page.getByText("Enter a JSON value. Text needs double quotes.")).toBeVisible();
  await expect(field).toBeFocused();
  await page.screenshot({ path: `${SHOTS}/custom-input-1440.png` });
  await expectAccessible(page);

  await field.fill('["A", "A"]');
  const request = page.waitForRequest("**/run");
  await page.keyboard.press("Control+'");
  expect((await request).postDataJSON()).toMatchObject({
    language: "python",
    custom_inputs: ['[["A", "A"]]'],
  });
  await expect(page.getByRole("heading", { name: "All 2 sample tests passed." })).toBeVisible();
  await announced(page, "All 2 sample tests passed.");
  await expect(page.getByText("checking a custom input")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/run-passed-1440.png` });
  await expectAccessible(page);

  await tab(page, "Test cases").click();
  await expect(field).toHaveValue('["A", "A"]');
  await page.getByRole("button", { name: "Remove custom input 1" }).click();
  await expect(page.getByRole("button", { name: "Add custom input" })).toBeFocused();
});

test("a class-design problem takes a list of calls", async ({ page }) => {
  await open(page, "/problems/seat-holds");
  await page.getByRole("button", { name: "Add custom input" }).click();
  await expect(page.getByRole("textbox", { name: "Calls" })).toBeFocused();
});

const FAILURES = [
  ["wrong_answer", "1 of 2 tests failed.", ["Expected", "Actual", "Printed output"]],
  ["compile_error", "Your code doesn't compile, so no tests ran.", ["Line 3, column 9"]],
  [
    "runtime_error",
    "1 of 2 tests failed: runtime error. 1 test didn't run.",
    [
      "IndexError: list index out of range",
      "Stack trace",
      "Printed output",
      "The rest was cut because your code printed too much.",
      "Not run",
    ],
  ],
  [
    "time_limit_exceeded",
    "1 of 2 tests failed: time limit exceeded. 1 test didn't run.",
    ["Your code was still running when the time limit ended, so it was stopped.", "4.0 s"],
  ],
  [
    "memory_limit_exceeded",
    "1 of 2 tests failed: memory limit exceeded.",
    ["Your code was stopped because it needed more memory than this problem allows."],
  ],
  [
    "output_limit_exceeded",
    "1 of 2 tests failed: output limit exceeded. 1 test didn't run.",
    ["Your code was stopped because it printed too much."],
  ],
  [
    "internal_error",
    "The test runner stopped working. This may not be caused by your code. Try again.",
    [],
  ],
] as const;

for (const [kind, summary, details] of FAILURES) {
  test(`shows ${kind.replaceAll("_", " ")}`, async ({ page }) => {
    await open(page);
    await write(page, `return 0  # mock:${kind}`);
    await page.getByRole("button", { name: "Run", exact: true }).click();
    const results = page.getByRole("tabpanel", { name: "Results" });
    await expect(results.getByRole("heading", { name: summary })).toBeVisible();
    await announced(page, summary);
    for (const detail of details)
      await expect(results.getByText(detail, { exact: true }).first()).toBeVisible();
    await page.screenshot({ path: `${SHOTS}/result-${kind}-1440.png` });
    await expectAccessible(page);
  });
}

test("a line number leads to the line", async ({ page }) => {
  await open(page);
  await write(page, "x = 1  # mock:compile_error\ny = 2");
  await page.keyboard.press("Control+'");
  await page.getByRole("button", { name: "Line 3, column 9" }).click();
  await expect(code(page)).toBeFocused();
  await expect(page.locator(".cm-activeLineGutter")).toHaveText("3");
  await page.keyboard.type("z");
  expect(await text(page)).toContain("        zx = 1");
  await expect(page.getByText(/Your code has changed since this result/)).toBeVisible();

  // From another language, the page goes back to the code that ran.
  await choose(page, "Language", "Java");
  await page.getByRole("button", { name: "Line 3, column 9" }).click();
  await expect(page.getByRole("textbox", { name: "Code editor, Python" })).toBeFocused();
  await expect(page.locator(".cm-activeLineGutter")).toHaveText("3");
});

test("Submit records the submission and can't run twice", async ({ page }) => {
  await open(page);
  await write(page, "return 1");
  let requests = 0;
  page.on("request", (request) => {
    if (request.method() === "POST" && request.url().endsWith("/submissions")) requests++;
  });
  await page.evaluate(() => {
    for (let i = 0; i < 3; i++)
      window.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true }));
  });
  await expect(page.getByRole("button", { name: "Submit" })).toHaveAttribute("aria-busy", "true");
  await expect(page.getByRole("heading", { name: "Accepted. All 15 tests passed." })).toBeVisible();
  expect(requests).toBe(1);
  await expect(page.getByText("13 hidden tests passed")).toBeVisible();
  await expect(page.getByText(/· Solved/)).toBeVisible();

  await tab(page, "Submissions").click();
  await expect(page.getByRole("row")).toHaveCount(3);
  await page.screenshot({ path: `${SHOTS}/submissions-1440.png` });
  await expectAccessible(page);
  await page.getByRole("button", { name: "Accepted" }).click();
  await expect(page.getByRole("heading", { name: "Accepted", exact: true })).toBeFocused();
  await expect(page.getByRole("tabpanel", { name: "Submissions" })).toContainText("return 1");
});

test("a run continues when the user leaves the page", async ({ page }) => {
  await open(page);
  await write(page, "return 1  # mock:slow");
  await page.keyboard.press("Control+Enter");
  await expect(page.getByText(/It is still going/)).toBeVisible({ timeout: 7_000 });
  await page.screenshot({ path: `${SHOTS}/slow-1440.png` });
  await page.getByRole("link", { name: "Learn", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Learn" })).toBeVisible();
  await expect(
    page.getByText("Shortest return: Accepted. All 15 tests passed.").first(),
  ).toBeVisible({
    timeout: 8_000,
  });
});

test("code saves by itself, per problem and language", async ({ page }) => {
  await open(page);
  const saved = page.waitForRequest("**/drafts/python");
  await write(page, "first = 1");
  await expect(page.getByText("Saving", { exact: true })).toBeVisible();
  await expect(page.getByText("Saved", { exact: true })).toBeVisible();
  expect((await saved).postData()).toContain("first = 1");

  await choose(page, "Language", "TypeScript");
  await expect(code(page)).toContainText("export function shortestReturn");
  await write(page, "// second");
  // Leave before the delay is over.
  await page.getByRole("link", { name: "Learn", exact: true }).click();
  await expect(page.getByRole("heading", { level: 1, name: "Learn" })).toBeVisible();
  await page.goBack();
  await expect(code(page)).toContainText("// second");
  await expect(page.getByRole("combobox", { name: "Language" })).toHaveText("TypeScript");
  await choose(page, "Language", "Python");
  await expect(code(page)).toContainText("first = 1");
});

test("closing the page sends the last change", async ({ page }) => {
  await open(page);
  await write(page, "late = 1");
  const saved = page.waitForRequest("**/drafts/python");
  await page.evaluate(() => window.dispatchEvent(new Event("pagehide")));
  expect((await saved).postData()).toContain("late = 1");
});

test("a failed save stays visible and is repeated", async ({ page, log }) => {
  await open(page);
  await write(page, "x = 1  # mock:save_error");
  const alert = page.getByRole("alert");
  await expect(alert).toContainText("Your code isn't saved. The disk is full.");
  await page.screenshot({ path: `${SHOTS}/save-failed-1440.png` });
  await expectAccessible(page);
  await page.keyboard.press("Backspace");
  await expect(alert).toBeHidden();
  await expect(page.getByText("Saved", { exact: true })).toBeVisible();
  expectOnlyFailedRequests(log);
});

test("reset asks first and can be undone", async ({ page }) => {
  await open(page);
  const starter = await text(page);
  await write(page, "keep = 1");
  await editorOption(page, "Reset to starter code");
  const dialog = page.getByRole("alertdialog", { name: "Reset to starter code?" });
  await expect(dialog).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/reset-1440.png` });
  await expectAccessible(page);
  await page.keyboard.press("Escape");
  expect(await text(page)).toContain("keep = 1");

  await editorOption(page, "Reset to starter code");
  const deleted = page.waitForRequest(
    (request) => request.method() === "DELETE" && request.url().endsWith("/drafts/python"),
  );
  await dialog.getByRole("button", { name: "Reset code" }).click();
  await deleted;
  await expect.poll(() => text(page)).toBe(starter);
  await code(page).click();
  await page.keyboard.press("Control+z");
  expect(await text(page)).toContain("keep = 1");
});

test("solutions open after a confirmation", async ({ page }) => {
  await open(page);
  await tab(page, "Solutions").click();
  await page.getByRole("tabpanel").getByRole("button", { name: "View solutions" }).click();
  const dialog = page.getByRole("alertdialog");
  await expect(dialog.getByRole("heading")).toHaveText("View solutions?");
  await expect(dialog.getByText("Working it out first is better practice.")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/solutions-confirm-1440.png` });
  await dialog.getByRole("button", { name: "Cancel" }).click();
  await expect(page.getByRole("heading", { name: "Remember the last position" })).toBeHidden();

  await page.getByRole("tabpanel").getByRole("button", { name: "View solutions" }).click();
  await dialog.getByRole("button", { name: "View solutions" }).click();
  await expect(page.getByRole("heading", { name: "Remember the last position" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Compare every pair" })).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/solutions-1440.png` });
  await expectAccessible(page);
  await choose(page, "Solution language", "Java");
  await expect(page.getByText("This approach has no Java code.", { exact: false })).toBeVisible();

  await page.getByRole("link", { name: "Problems", exact: true }).click();
  await expect(page.getByRole("row", { name: /Shortest return/ })).toContainText(
    "Solutions viewed",
  );
});

test("a problem with Python solutions only says so", async ({ page }) => {
  await open(page, "/problems/count-stair-routes");
  await tab(page, "Solutions").click();
  await expect(page.getByText(/only available in Python/)).toBeVisible();
});

test("Help Me highlights the problem and the code", async ({ page }) => {
  await open(page);
  await write(page, "return -1");
  await page.getByRole("button", { name: "Help Me" }).click();
  await expect(page.getByRole("heading", { name: "Hint level 1 of 5" })).toBeVisible();
  await announced(page, /^Hint level 1 of 5\./);
  const inStatement = page.locator("mark[role=button]");
  await expect(inStatement).toHaveText("If no plate appears twice, return");
  await expect(marks(page)).toHaveCount(2);
  const notes = page.getByRole("list", { name: "Notes" }).getByRole("listitem");
  await expect(notes).toHaveCount(3);

  // From a highlight to its note.
  await tab(page, "Results").click();
  await inStatement.press("Enter");
  await expect(tab(page, "Hint")).toHaveAttribute("aria-selected", "true");
  const clue = notes.filter({ hasText: "This case needs its own result." });
  await expect(clue.getByRole("button", { pressed: true })).toBeVisible();
  await announced(page, "Clue: This case needs its own result.");
  await marks(page).last().click();
  const mistake = notes.filter({ hasText: "Which inputs reach this line" });
  await expect(mistake.getByRole("button", { pressed: true })).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/hint-note-1440.png` });
  await expectAccessible(page);

  // From a note to its highlight.
  await tab(page, "Submissions").click();
  await clue.getByRole("button", { name: /^Clue/ }).click();
  await expect(inStatement).toBeFocused();
  await mistake.getByRole("button", { name: /^Possible mistake/ }).click();
  await expect(code(page)).toBeFocused();
  await expect(page.locator(".cm-activeLineGutter")).toHaveText("3");

  // An edit elsewhere keeps a highlight, and an edit inside removes it with its note.
  await page.keyboard.press("Control+Home");
  await page.keyboard.type("# start\n");
  await expect(marks(page)).toHaveCount(2);
  await page.keyboard.press("Control+End");
  await page.keyboard.press("Backspace");
  await expect(marks(page)).toHaveCount(1);
  await expect(mistake).toBeHidden();
  await expect(notes).toHaveCount(2);

  await notes
    .last()
    .getByRole("button", { name: /^Dismiss note/ })
    .click();
  await expect(marks(page)).toHaveCount(0);
  await page.getByRole("button", { name: "Clear highlights" }).click();
  await expect(page.locator(".tutor-mark")).toHaveCount(0);

  for (const level of [2, 3, 4, 5]) {
    await page.getByRole("button", { name: "More help" }).click();
    await expect(
      page.getByRole("heading", { name: `Hint level ${String(level)} of 5` }),
    ).toBeVisible();
  }
  await expect(page.getByRole("button", { name: "More help" })).toBeDisabled();
});

test("highlights land in the right place after edits during the wait", async ({ page }) => {
  await open(page);
  await write(page, "return -1  # mock:slow");
  await page.getByRole("button", { name: "Help Me" }).click();
  await code(page).click();
  await page.keyboard.press("Control+Home");
  await page.keyboard.type("# a new first line\n");
  await page.keyboard.press("Control+End");
  await page.keyboard.type("!");
  await expect(page.getByRole("heading", { name: "Hint level 1 of 5" })).toBeVisible({
    timeout: 10_000,
  });
  await expect(marks(page)).toHaveCount(2);
  await expect(marks(page).last()).toHaveText("return -1  # mock:slow");

  // This time the text itself changes, so only the other highlight is left.
  await page.getByRole("button", { name: "More help" }).click();
  await code(page).click();
  await page.keyboard.press("Control+End");
  await page.keyboard.press("Backspace");
  await page.keyboard.press("Backspace");
  await expect(page.getByRole("heading", { name: "Hint level 2 of 5" })).toBeVisible({
    timeout: 10_000,
  });
  await expect(marks(page)).toHaveCount(1);
  await expect(marks(page)).toContainText("def shortest_return");
});

test("says when a hint was written in advance", async ({ page }) => {
  await open(page);
  await write(page, "return -1  # mock:authored");
  await page.getByRole("button", { name: "Help Me" }).click();
  await expect(page.getByText(/The tutor is unavailable, so this hint was written/)).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/hint-authored-1440.png` });
});

test("shortcuts work inside the editor, also in Vim mode", async ({ page }) => {
  await open(page);
  await page.getByRole("button", { name: "Submit" }).focus();
  await expect(page.getByText("Ctrl+Enter")).toBeVisible();
  await page.getByRole("button", { name: "Run", exact: true }).focus();
  await expect(page.getByText("Ctrl+'")).toBeVisible();

  await editorOption(page, "Editor settings");
  await page.getByRole("switch", { name: "Vim keybindings" }).click();
  await page.getByRole("switch", { name: "Timer" }).click();
  await choose(page, "Font size", "18 px");
  await page.screenshot({ path: `${SHOTS}/settings-1440.png` });
  await expectAccessible(page, { popup: true });
  await page.keyboard.press("Escape");
  await expect(page.locator(".cm-editor")).toHaveCSS("font-size", "18px");
  await expect(page.getByRole("button", { name: /^Timer, 0:0/ })).toBeVisible();

  await code(page).click();
  await expect(page.getByText("--NORMAL--")).toBeVisible();
  await page.keyboard.type("ggdd");
  expect(await text(page)).not.toContain("class Solution");
  await page.keyboard.type("Oreturn 7");
  await page.keyboard.press("Control+Enter");
  await expect(page.getByRole("heading", { name: "Accepted. All 15 tests passed." })).toBeVisible();
  expect((await text(page)).startsWith("return 7\n")).toBe(true);
  await page.keyboard.press("Escape");
  await page.keyboard.press("Control+'");
  await expect(page.getByRole("heading", { name: "All 2 sample tests passed." })).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/vim-1440.png` });
  await expectAccessible(page);

  // Escape and then Tab leaves the editor in Vim mode too.
  await code(page).focus();
  await page.keyboard.press("Escape");
  await page.keyboard.press("Tab");
  await expect(code(page)).not.toBeFocused();
});

test("search and replace", async ({ page }) => {
  await open(page);
  await write(page, "a = 1\nb = a");
  await editorOption(page, "Find and replace");
  const find = page.getByRole("textbox", { name: "Find" });
  await expect(find).toBeFocused();
  await find.fill("shortest_return");
  await page.getByRole("textbox", { name: "Replace" }).fill("renamed");
  await page.screenshot({ path: `${SHOTS}/find-1440.png` });
  await expectAccessible(page);
  await page.getByRole("button", { name: "Replace all" }).click();
  expect(await text(page)).toContain("def renamed(self");
});

test("each language has its own grammar and indentation", async ({ page }) => {
  await open(page);
  for (const [language, start] of [
    ["Java", "class Solution {"],
    ["C++", "class Solution {"],
    ["JavaScript", "/**"],
    ["TypeScript", "export function"],
  ] as const) {
    await choose(page, "Language", language);
    await expect(page.getByRole("textbox", { name: `Code editor, ${language}` })).toContainText(
      start,
    );
    await expect(page.locator(".cm-content .tok-keyword").first()).toBeVisible();
  }
  await code(page).click();
  await page.keyboard.press("Control+Home");
  await page.keyboard.type("if (true) {\nx");
  expect(await text(page)).toMatch(/^if \(true\) \{\n {2}x/);
});

test("the page works with only the keyboard", async ({ page }) => {
  await open(page);
  await page.locator("main").focus();
  const names: string[] = [];
  for (let i = 0; i < 10; i++) {
    await page.keyboard.press("Tab");
    names.push(
      await page.evaluate(() => {
        const e = document.activeElement;
        const labelledBy = e?.getAttribute("aria-labelledby")?.split(" ")[0];
        const label = labelledBy && document.getElementById(labelledBy)?.textContent;
        return (e?.getAttribute("aria-label") ?? (label || e?.textContent.trim())) || "";
      }),
    );
    if (names.at(-1)?.startsWith("Code editor")) break;
  }
  expect(names).toEqual([
    "Help Me",
    "Run",
    "Submit",
    "Description",
    expect.stringMatching(/Description|Easy/),
    "Resize problem and editor",
    "Language",
    "Editor options",
    "Code editor, Python",
  ]);
  // Tab indents, and Escape first lets it leave.
  await page.keyboard.press("Control+End");
  await page.keyboard.type("return 1");
  await page.keyboard.press("Tab");
  await expect(code(page)).toBeFocused();
  await page.screenshot({ path: `${SHOTS}/focus-editor-1440.png` });
  await page.keyboard.press("Escape");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("separator", { name: "Resize editor and results" })).toBeFocused();
  await page.keyboard.press("Tab");
  await expect(tab(page, "Test cases")).toBeFocused();
  await page.keyboard.press("ArrowRight");
  await expect(tab(page, "Results")).toHaveAttribute("aria-selected", "true");
});

test("explains a sandbox that isn't available", async ({ page, log }) => {
  await open(page);
  await write(page, "return 1  # mock:sandbox_unavailable");
  await page.keyboard.press("Control+'");
  await expect(page.getByRole("alert")).toContainText("Can't run your code");
  await expect(page.getByRole("alert")).toContainText("Check that Docker is running.");
  await page.screenshot({ path: `${SHOTS}/sandbox-error-1440.png` });
  await page.keyboard.press("End");
  for (let i = 0; i < "sandbox_unavailable".length; i++) await page.keyboard.press("Backspace");
  await page.getByRole("button", { name: "Try again" }).click();
  await expect(page.getByRole("heading", { name: "All 2 sample tests passed." })).toBeVisible();
  expectOnlyFailedRequests(log);
});

/** A server whose health check and problem the test decides. */
async function serve(page: Page, sandbox: "ready" | "unavailable") {
  const problem = {
    slug: "sum",
    title: "Sum",
    difficulty: "easy",
    topics: ["math-geometry"],
    bank: "core",
    status: "not_started",
    solutions_viewed: false,
    statement: "Add two numbers.",
    examples: [],
    constraints: [],
    params: [{ name: "a", type_label: "integer" }],
    starter_code: { python: "class Solution:\n    pass\n" },
    drafts: {},
    solution_languages: ["python"],
    hint_level: 0,
  };
  await page.route("**/api/v1/**", (route) => {
    const path = new URL(route.request().url()).pathname.replace("/api/v1", "");
    if (path === "/health")
      return route.fulfill({
        json: { version: "1", product_name: "Interview prep", sandbox, tutor: "off" },
      });
    if (path === "/problems/sum") return route.fulfill({ json: problem });
    return route.abort();
  });
}

test("Run and Submit are off while the sandbox is down", async ({ page, log }) => {
  await serve(page, "unavailable");
  await page.goto(`${NO_BACKEND}/problems/sum`);
  // The settings can't load either, and the defaults take their place.
  await expect(code(page)).toBeVisible();
  await expect(page.getByText(/the sandbox isn't available/)).toBeVisible();
  await expect(page.getByRole("button", { name: "Run", exact: true })).toBeDisabled();
  await expect(page.getByRole("button", { name: "Submit" })).toBeDisabled();
  await expect(page.getByRole("button", { name: "Help Me" })).toBeEnabled();
  await page.screenshot({ path: `${SHOTS}/sandbox-down-1440.png` });
  await expectAccessible(page);
  expectOnlyFailedRequests(log);
});

test("keeps the code while the backend is unreachable", async ({ page, log }) => {
  await serve(page, "ready");
  await page.goto(`${NO_BACKEND}/problems/sum`);
  await expect(code(page)).toBeVisible();
  await write(page, "x = 1");
  await expect(page.getByRole("alert")).toContainText("Can't reach the backend.");
  await page.keyboard.press("Control+'");
  await expect(page.getByText("Can't run your code")).toBeVisible();
  await page.getByRole("button", { name: "Help Me" }).click();
  await expect(page.getByText("Can't get a hint", { exact: true })).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/offline-1440.png` });
  await expectAccessible(page);
  expect(await text(page)).toContain("x = 1");

  // The save repeats by itself once the backend answers.
  await page.route("**/drafts/python", (route) => route.fulfill({ status: 204 }));
  await expect(page.getByText("Saved", { exact: true })).toBeVisible({ timeout: 8_000 });
  expectOnlyFailedRequests(log);
});

test("the editor passes on the CSP nonce", async ({ page }) => {
  await page.addInitScript(() => {
    document.addEventListener("DOMContentLoaded", () => {
      const meta = document.createElement("meta");
      meta.name = "csp-nonce";
      meta.content = "abc123";
      document.head.append(meta);
    });
  });
  await open(page);
  expect(
    await page.evaluate(() =>
      [...document.querySelectorAll("style")]
        .filter((style) => style.textContent.includes(".cm-"))
        .map((style) => style.nonce),
    ),
  ).toContain("abc123");
});
