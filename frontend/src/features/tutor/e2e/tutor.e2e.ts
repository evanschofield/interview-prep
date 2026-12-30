import { AxeBuilder } from "@axe-core/playwright";
import { expect, test as base, type Page } from "@playwright/test";

const SHOTS = "../test-results/tutor-ui";
const OFFLINE = "http://127.0.0.1:5175";

// Every test fails on any console warning or error.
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

/** The browser itself logs each response with an error status. */
function allowFailedRequests(log: string[]) {
  expect(log.filter((line) => !line.includes("Failed to load resource"))).toEqual([]);
  log.length = 0;
}

async function expectAccessible(page: Page) {
  const { violations } = await new AxeBuilder({ page }).analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" | ")}`)).toEqual([]);
}

/** Takes the picture at both sizes, and checks each one. */
async function capture(page: Page, name: string) {
  for (const [width, height] of [
    [1440, 900],
    [1024, 768],
  ] as const) {
    await page.setViewportSize({ width, height });
    await page.screenshot({ path: `${SHOTS}/${name}-${String(width)}.png` });
    await expectAccessible(page);
    const wide = await page
      .locator("#tutor-panel, #tutor-panel [aria-label=Messages]")
      .evaluateAll((all) => all.filter((e) => e.scrollWidth > e.clientWidth).length);
    expect(wide).toBe(0);
  }
  await page.setViewportSize({ width: 1440, height: 900 });
}

async function open(page: Page, path: string) {
  await page.goto(path);
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.getByRole("button", { name: "Tutor", exact: true }).click();
  const panel = page.locator("#tutor-panel");
  await expect(panel.getByText(/is ready/)).toBeVisible();
  return {
    panel,
    box: panel.getByRole("textbox", { name: "Message" }),
    conversation: panel.getByRole("list", { name: "Conversation" }),
    messages: panel.getByRole("region", { name: "Messages" }),
    stop: panel.getByRole("button", { name: "Stop" }),
    retry: panel.getByRole("button", { name: "Retry" }),
  };
}

/** Selects the first paragraph of the lesson that has this text. */
async function selectParagraph(page: Page, text: string) {
  await page
    .locator("main p", { hasText: text })
    .first()
    .evaluate((element) => {
      document.getSelection()?.selectAllChildren(element);
    });
}

const PAGES = [
  ["home", "/", /study plans/],
  ["problem", "/problems/shortest-return", /doesn't give the answer until/],
  ["lesson", "/learn/hash-tables", /explains this lesson/],
] as const;

for (const [name, path, scope] of PAGES)
  test(`${name} has its own conversation and a streamed reply`, async ({ page }) => {
    const { panel, box, conversation, stop } = await open(page, path);
    await expect(panel.getByText(scope)).toBeVisible();
    await expect(conversation.getByRole("listitem")).toHaveCount(2);
    await capture(page, `${name}-saved`);
    await box.fill("What should I look at first?");
    await box.press("Enter");
    await expect(stop).toBeVisible();
    await expect(box).toHaveValue("");
    await expect(stop).toBeHidden();
    await expect(conversation.locator(":scope > li")).toHaveCount(4);
    await expect(page.locator("[aria-live=polite]", { hasText: "The tutor replied:" })).toHaveCount(
      1,
    );
    await capture(page, `${name}-reply`);
  });

test("a chat after a Help Me hint sends the code from the editor", async ({ page }) => {
  await page.goto("/problems/shortest-return");
  const editor = page.locator(".cm-content");
  await expect(editor).toBeVisible();
  await editor.click();
  await page.keyboard.press("Control+End");
  await page.keyboard.type("# my own note");
  await page.getByRole("button", { name: "Help Me" }).click();
  await expect(page.getByRole("heading", { name: /Hint level 1/ })).toBeVisible();
  await page.getByRole("button", { name: "Tutor", exact: true }).click();
  const panel = page.locator("#tutor-panel");
  const request = page.waitForRequest("**/tutor/chat");
  await panel.getByRole("textbox", { name: "Message" }).fill("What does that hint mean?");
  await page.keyboard.press("Enter");
  const body = (await request).postDataJSON() as Record<string, unknown>;
  expect(Object.keys(body).toSorted()).toEqual(["code", "language", "message", "page", "retry"]);
  expect(body["language"]).toBe("python");
  expect(body["code"]).toContain("# my own note");
  await expect(panel.getByRole("button", { name: "Stop" })).toBeHidden();
  await expect(panel.getByRole("listitem")).toHaveCount(4);
  // The hint and its highlights stay while the user talks to the tutor.
  await expect(page.getByRole("heading", { name: /Hint level 1/ })).toBeVisible();
  await capture(page, "help-me-chat");
});

test("a page without messages says what to ask", async ({ page }) => {
  const { panel } = await open(page, "/problems/larger-than-parent");
  await expect(panel.getByText("No messages on this page yet")).toBeVisible();
  await expect(panel.getByRole("button", { name: "Clear" })).toBeDisabled();
  await capture(page, "empty");
});

test("Stop keeps the question, and Retry answers it", async ({ page }) => {
  const { panel, box, conversation, stop, retry } = await open(page, "/problems/seat-holds");
  await box.fill("mock:slow Where do I start?");
  await box.press("Enter");
  await expect(conversation.getByText(/Start with the/)).toBeVisible();
  await capture(page, "streaming");
  await stop.press("Enter");
  await expect(box).toBeFocused();
  await expect(panel.getByText(/This part of the reply isn't saved/)).toBeVisible();
  await capture(page, "stopped");

  // Another page and back: the backend has the question and not the partial reply.
  await page.getByRole("link", { name: "Learn", exact: true }).click();
  await expect(panel.getByText("What should I study first?")).toBeVisible();
  await page.goBack();
  await expect(panel.getByText("This question has no reply yet.")).toBeVisible();
  await expect(conversation.getByRole("listitem")).toHaveCount(1);
  await capture(page, "unanswered");

  await retry.click();
  await expect(box).toBeFocused();
  await expect(conversation.getByText(/there is one plate\?/)).toBeVisible({ timeout: 15_000 });
  await expect(stop).toBeHidden();
  await expect(conversation.getByRole("listitem")).toHaveCount(2);
});

test("the queue, a withdrawn reply, an error and a dropped connection", async ({ page, log }) => {
  const { panel, box, conversation, retry } = await open(page, "/problems/seat-holds");
  await box.fill("mock:queued mock:replace mock:slow Is a map right?");
  await box.press("Enter");
  await expect(panel.getByText("Waiting in the queue, position 2.")).toBeVisible();
  await capture(page, "queued");
  await expect(conversation.getByText(/Store each plate/)).toBeVisible();
  await expect(conversation.getByText(/was withdrawn/)).toBeVisible();
  await expect(conversation.getByText(/Store each plate/)).toBeHidden();
  await expect(retry).toBeVisible({ timeout: 15_000 });
  await expect(conversation.getByText(/was withdrawn/)).toBeVisible();
  await capture(page, "withdrawn");

  await box.fill("mock:error And now?");
  await box.press("Enter");
  await expect(panel.getByText(/The tutor can't answer right now/)).toBeVisible();
  await capture(page, "error");
  await box.fill("mock:dropped Again?");
  await box.press("Enter");
  await expect(panel.getByText(/connection closed before/)).toBeVisible();
  await capture(page, "dropped");

  await box.fill("mock:busy One more");
  await box.press("Enter");
  await expect(panel.getByText(/too many questions waiting/)).toBeVisible();
  await expect(box).toHaveValue("mock:busy One more");
  await capture(page, "busy");
  allowFailedRequests(log);
});

test("changing page during a reply never mixes conversations", async ({ page }) => {
  const { panel, box, conversation, stop } = await open(page, "/problems/seat-holds");
  await box.fill("mock:slow First page");
  await box.press("Enter");
  await expect(conversation.getByText(/Start with/)).toBeVisible();
  await page.getByRole("link", { name: "Learn", exact: true }).click();
  await expect(panel.getByText("What should I study first?")).toBeVisible();
  await expect(stop).toBeHidden();
  await page.waitForTimeout(1500);
  await expect(panel.getByText(/Start with the smallest/)).toBeHidden();
  await expect(conversation.getByRole("listitem")).toHaveCount(2);

  await box.fill("mock:slow Second page");
  await box.press("Enter");
  await expect(stop).toBeVisible();
  await panel.getByRole("button", { name: "Close tutor" }).click();
  await page.getByRole("button", { name: "Tutor", exact: true }).click();
  await expect(panel.getByText("mock:slow Second page")).toBeVisible();
  await expect(panel.getByText("This question has no reply yet.")).toBeVisible();
});

test("Clear asks first, with the keyboard only", async ({ page }) => {
  const { panel, box } = await open(page, "/problems/shortest-return");
  const clear = panel.getByRole("button", { name: "Clear" });
  await clear.focus();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "Cancel" })).toBeFocused();
  await capture(page, "clear");
  await page.keyboard.press("Escape");
  await expect(clear).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(page.getByRole("button", { name: "Cancel" })).toBeFocused();
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(panel.getByText("No messages on this page yet")).toBeVisible();
  await expect(box).toBeFocused();
});

test("the whole panel works with only the keyboard", async ({ page }) => {
  await page.goto("/problems/shortest-return");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.getByRole("button", { name: "Tutor", exact: true }).focus();
  await page.keyboard.press("Enter");
  const panel = page.locator("#tutor-panel");
  await expect(panel.getByRole("button", { name: "Retry" })).toBeVisible();
  await expect(panel.getByRole("heading", { name: "Tutor" })).toBeFocused();
  const names: string[] = [];
  for (let i = 0; i < 5; i++) {
    await page.keyboard.press("Tab");
    names.push(
      await page.evaluate(() => {
        const e = document.activeElement;
        return (
          e?.getAttribute("aria-label") ?? (e?.textContent || e?.getAttribute("placeholder")) ?? ""
        );
      }),
    );
    if (i === 2) await page.screenshot({ path: `${SHOTS}/focus-messages-1440.png` });
  }
  expect(names).toEqual(["Close tutor", "Clear", "Messages", "Retry", "Ask the tutor"]);
  await page.keyboard.type("mock:slow One");
  await page.keyboard.press("Shift+Enter");
  await page.keyboard.type("Two");
  await page.keyboard.press("Enter");
  await expect(panel.getByRole("button", { name: "Stop" })).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(panel.getByRole("button", { name: "Stop" })).toBeFocused();
  await page.keyboard.press("Enter");
  await expect(panel.getByRole("textbox")).toBeFocused();
  await page.keyboard.press("Shift+Tab");
  await expect(panel.getByRole("button", { name: "Retry" })).toBeFocused();
});

test("asks about a selection with the keyboard, while the panel is closed", async ({ page }) => {
  await page.goto("/learn/hash-tables");
  await expect(page.locator("main p").first()).toBeVisible();
  const text = (await page.locator("main p").first().textContent()) ?? "";
  await selectParagraph(page, text);
  const ask = page.getByRole("button", { name: "Ask about this" });
  await expect(ask).toBeVisible();
  await expect(page.locator("#tutor-panel")).toBeHidden();
  await capture(page, "selection");
  await page.keyboard.press("Escape");
  await expect(ask).toBeHidden();

  await page.evaluate(() => document.getSelection()?.removeAllRanges());
  await page.waitForTimeout(400);
  await selectParagraph(page, text);
  await expect(ask).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(ask).toBeFocused();
  await page.keyboard.press("Enter");
  const panel = page.locator("#tutor-panel");
  const box = panel.getByRole("textbox", { name: "Message" });
  await expect(box).toBeFocused();
  await expect(panel.getByText("About this text")).toBeVisible();
  await expect(ask).toBeHidden();
  await capture(page, "asking");
  const remove = panel.getByRole("button", { name: "Remove the selected text" });
  await remove.press("Enter");
  await expect(panel.getByText("About this text")).toBeHidden();
  await expect(box).toBeFocused();

  await selectParagraph(page, text);
  await ask.click();
  await box.fill("Can you give an example?");
  await box.press("Enter");
  await expect(panel.getByRole("button", { name: "Stop" })).toBeHidden();
  await expect(panel.getByText("About this text")).toBeHidden();
  await expect(panel.locator("blockquote")).toHaveText(text);
  await capture(page, "asked");
});

test("a mouse selection offers the button next to the text", async ({ page }) => {
  await page.goto("/learn/hash-tables");
  const paragraph = page.locator("main p").first();
  await expect(paragraph).toBeVisible();
  // The code that watches the selection loads after the page.
  await page.waitForLoadState("networkidle");
  const box = await paragraph.boundingBox();
  if (!box) throw new Error("The paragraph has no box.");
  await page.mouse.move(box.x + 2, box.y + 8);
  await page.mouse.down();
  await page.mouse.move(box.x + 200, box.y + 8, { steps: 5 });
  const ask = page.getByRole("button", { name: "Ask about this" });
  await page.waitForTimeout(400);
  await expect(ask).toBeHidden();
  await page.mouse.up();
  await expect(ask).toBeVisible();
  const place = await ask.boundingBox();
  if (!place) throw new Error("The button has no box.");
  expect(Math.abs(place.y - box.y)).toBeLessThan(60);
  await page.keyboard.press("Control+a");
  await expect(ask).toBeVisible();
  await ask.click();
  await expect(page.getByText(/the first 2,000 characters/)).toBeVisible();
});

test("follows new text only at the bottom, and stays smooth", async ({ page }) => {
  const { box, conversation, messages, retry } = await open(page, "/learn/hash-tables");
  await page.evaluate(() => {
    const times: number[] = [];
    Object.assign(window, { longTasks: times });
    new PerformanceObserver((list) => {
      for (const entry of list.getEntries()) times.push(entry.duration);
    }).observe({ type: "longtask" });
  });
  const gap = () =>
    messages.evaluate((e) => Math.round(e.scrollHeight - e.scrollTop - e.clientHeight));
  await box.fill("mock:long Compare the methods");
  await box.press("Enter");
  await expect(conversation.getByRole("table")).toBeVisible();
  await expect(conversation.getByText(/has 200 keys/)).toBeVisible();
  expect(await gap()).toBeLessThan(60);
  await messages.hover();
  await page.mouse.wheel(0, -200);
  await expect.poll(gap).toBeGreaterThan(100);
  const top = await messages.evaluate((e) => e.scrollTop);
  await expect(retry).toBeVisible({ timeout: 20_000 });
  // The wheel may still be moving up a little, but new text must not pull the view down.
  expect(await messages.evaluate((e) => e.scrollTop)).toBeLessThanOrEqual(top);
  const longest = await page.evaluate(() =>
    Math.max(0, ...(window as unknown as { longTasks: number[] }).longTasks),
  );
  expect(longest).toBeLessThan(200);
  await conversation.getByRole("table").scrollIntoViewIfNeeded();
  await capture(page, "long");
});

for (const [state, text] of [
  ["loading", "is loading"],
  ["unloaded", "isn't loaded"],
  ["unavailable", "The tutor isn't available"],
  ["off", "Turn it on in Settings to ask questions"],
] as const)
  test(`explains the state ${state}`, async ({ page, log }) => {
    const { panel, box } = await open(page, "/problems/shortest-return");
    await box.fill(`mock:${state}`);
    await box.press("Enter");
    await expect(panel.getByText(text)).toBeVisible();
    await expect(panel.getByRole("button", { name: "Stop" })).toBeHidden();
    await capture(page, `state-${state}`);
    allowFailedRequests(log);
  });

test("explains that the backend is unreachable", async ({ page, log }) => {
  await page.route("**/api/v1/**", (route) => route.abort());
  await page.goto(`${OFFLINE}/learn`);
  await page.getByRole("button", { name: "Tutor", exact: true }).click();
  const panel = page.locator("#tutor-panel");
  await expect(panel.getByText("The tutor is offline")).toBeVisible();
  await expect(panel.getByRole("alert")).toBeVisible();
  await capture(page, "state-offline");
  await panel.getByRole("textbox").fill("Later");
  await expect(panel.getByRole("button", { name: "Send" })).toBeDisabled();
  allowFailedRequests(log);
});

test("shows a length counter near the limit", async ({ page }) => {
  const { panel, box } = await open(page, "/problems/seat-holds");
  await box.fill("a".repeat(4120));
  await expect(panel.getByText(/4,120 of 4,000 characters/)).toBeVisible();
  await expect(panel.getByRole("button", { name: "Send" })).toBeDisabled();
  await capture(page, "too-long");
});

test("fits on a phone", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const { box } = await open(page, "/learn/hash-tables");
  await box.fill("What is a slot?");
  await box.press("Enter");
  await expect(page.getByRole("button", { name: "Stop" })).toBeHidden();
  await page.screenshot({ path: `${SHOTS}/lesson-390.png` });
  await expectAccessible(page);
});
