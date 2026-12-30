import { AxeBuilder } from "@axe-core/playwright";
import { expect, test as base, type Page } from "@playwright/test";

const SHOTS = "../test-results/design-system";
const GALLERY = "/src/design/gallery/index.html";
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

/**
 * `popup` is for an open menu, list or toast. They render at the end of the body, outside the landmarks,
 * which the best-practice rule "region" reports although it is how these patterns work.
 */
async function expectAccessible(page: Page, { popup = false } = {}) {
  const { violations } = await new AxeBuilder({ page })
    .disableRules(popup ? ["region"] : [])
    .analyze();
  expect(violations.map((v) => `${v.id}: ${v.nodes.map((n) => n.html).join(" | ")}`)).toEqual([]);
}

async function expectNoSidewaysScroll(page: Page) {
  const wide = await page.evaluate(() =>
    [document.documentElement, document.querySelector("main")]
      .filter((e) => e && e.scrollWidth > e.clientWidth)
      .map((e) => e?.tagName),
  );
  expect(wide).toEqual([]);
}

const ROUTES = [
  ["home", "/", "Home"],
  ["problems", "/problems", "Problems"],
  ["problem", "/problems/shortest-return", "Shortest return"],
  ["learn", "/learn", "Learn"],
  ["lesson", "/learn/hash-tables", "Hash tables"],
  ["system-design", "/system-design", "System design"],
  ["design-prompt", "/system-design/clinic-reminders", "Clinic appointment reminders"],
  ["rapid-fire", "/rapid-fire", "Rapid fire"],
  ["progress", "/progress", "Progress"],
  ["settings", "/settings", "Settings"],
  ["about", "/about", "About"],
  ["not-found", "/nothing-here", "Page not found"],
] as const;
const PHONE = ["learn", "lesson", "rapid-fire"];

for (const [name, path, heading] of ROUTES) {
  for (const [width, height] of [
    [1440, 900],
    [1024, 768],
    ...(PHONE.includes(name) ? [[390, 844] as const] : []),
  ] as const) {
    test(`${name} at ${String(width)}px`, async ({ page }) => {
      await page.setViewportSize({ width, height });
      await page.goto(path);
      await expect(
        page.getByRole("heading", { level: 1, name: heading, exact: true }),
      ).toBeVisible();
      await expect(page).toHaveTitle(`${heading} - Interview prep`);
      await page.waitForLoadState("networkidle");
      await page.screenshot({ path: `${SHOTS}/${name}-${String(width)}.png` });
      await expectAccessible(page);
      await expectNoSidewaysScroll(page);

      await page.getByRole("button", { name: "Tutor", exact: true }).click();
      await expect(page.getByRole("list", { name: "Conversation" })).toBeVisible();
      await page.screenshot({ path: `${SHOTS}/${name}-${String(width)}-tutor.png` });
      await expectAccessible(page);
      await expectNoSidewaysScroll(page);
      const main = await page.locator("main").boundingBox();
      const tutor = await page.locator("#tutor-panel").boundingBox();
      if (!main || !tutor) throw new Error("The page or the tutor has no box.");
      expect(tutor.x >= main.x + main.width || tutor.y >= main.y + main.height).toBe(true);
    });
  }
}

test("search opens with the keyboard and opens a result", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  await page.keyboard.press("Control+k");
  const input = page.getByRole("combobox", { name: "Search" });
  await expect(input).toBeFocused();
  await expectAccessible(page);
  await page.keyboard.type("hash");
  await expect(page.getByRole("option")).toHaveCount(1);
  await expect(page.getByText("1 result")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/search-1440.png` });
  await expectAccessible(page);
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL("/learn/hash-tables#complexity");
  await expect(page.getByRole("heading", { name: "Complexity" })).toBeInViewport();
  await expect(page.getByRole("dialog")).toBeHidden();

  await page.keyboard.press("Control+k");
  await expect(input).toHaveValue("");
  await page.keyboard.type("zzz");
  await expect(page.getByText('Nothing matches "zzz".')).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toBeHidden();
});

test("the keyboard reaches everything in order", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("link", { name: "Continue" })).toBeVisible();
  const names: string[] = [];
  for (let i = 0; i < 15; i++) {
    await page.keyboard.press("Tab");
    names.push(
      await page.evaluate(() => {
        const e = document.activeElement;
        return e?.getAttribute("aria-label") ?? e?.textContent.trim() ?? "";
      }),
    );
    if (i === 0) await page.screenshot({ path: `${SHOTS}/skip-link-1440.png` });
    if (i === 2) await page.screenshot({ path: `${SHOTS}/focus-1440.png` });
  }
  expect(names).toEqual([
    "Skip to content",
    "Home",
    "Problems",
    "Learn",
    "System design",
    "Rapid fire",
    "Progress",
    "SearchCtrl+K",
    "Settings",
    "About",
    "Tutor",
    "Continue",
    "Open rapid fire",
    "Open problem",
    expect.any(String),
  ]);
});

test("the skip link and navigation move focus to the page", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("link", { name: "Continue" })).toBeVisible();
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(page.locator("main")).toBeFocused();
  await page.getByRole("link", { name: "Learn", exact: true }).press("Enter");
  await expect(page.getByRole("heading", { level: 1, name: "Learn" })).toBeVisible();
  await expect(page.locator("main")).toBeFocused();
  await expect(page.getByRole("link", { name: "Hash tables" })).toBeVisible();
  await page.keyboard.press("Tab");
  await expect(page.getByRole("link", { name: "Hash tables" })).toBeFocused();
});

test("the tutor takes focus when it opens and gives it back", async ({ page }) => {
  await page.goto("/problems/shortest-return");
  const toggle = page.getByRole("button", { name: "Tutor", exact: true });
  await toggle.press("Enter");
  await expect(page.getByRole("heading", { name: "Tutor" })).toBeFocused();
  await page.keyboard.press("Tab");
  await page.keyboard.press("Enter");
  await expect(toggle).toBeFocused();
  await expect(page.locator("#tutor-panel")).toBeHidden();
});

test("the menu replaces the navigation in a narrow window", async ({ page }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto("/learn");
  await page.getByRole("button", { name: "Menu" }).press("Enter");
  await expect(page.getByRole("menu")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/menu-390.png` });
  await expectAccessible(page, { popup: true });
  await page.getByRole("menuitem", { name: "Rapid fire" }).press("Enter");
  await expect(page.getByRole("heading", { level: 1, name: "Rapid fire" })).toBeVisible();
});

test("filters live in the URL", async ({ page }) => {
  await page.goto("/problems?difficulty=medium&sort=-title");
  await expect(page.getByText("2 of 3 problems")).toBeVisible();
  await expect(page.getByRole("row").nth(1)).toContainText("Seat holds");
  await page.getByRole("searchbox", { name: "Title" }).fill("none like this");
  await expect(page.getByText("No problems match these filters.")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/problems-empty-1440.png` });
  await expectAccessible(page);
  await page.getByRole("button", { name: "Clear filters" }).click();
  await expect(page.getByText("3 of 3 problems")).toBeVisible();

  await page.getByRole("combobox", { name: "Status" }).press("Enter");
  await page.keyboard.type("Solv");
  await page.screenshot({ path: `${SHOTS}/select-1440.png` });
  await expectAccessible(page, { popup: true });
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL("/problems?status=solved");
});

test("a missing problem explains itself", async ({ page, log }) => {
  await page.goto("/problems/no-such-problem");
  await expect(page.getByRole("alert")).toContainText("Nothing has that name.");
  await page.screenshot({ path: `${SHOTS}/problem-error-1440.png` });
  await expectAccessible(page);
  // The browser itself logs a 404 response.
  expect(log.filter((line) => !line.includes("404"))).toEqual([]);
  log.length = 0;
});

test("the page loads by itself when the backend comes back", async ({ page, log }) => {
  let requests = 0;
  await page.route("**/api/v1/**", (route) => {
    if (route.request().url().includes("topics")) requests++;
    return route.abort();
  });
  await page.goto(`${OFFLINE}/rapid-fire`);
  await expect(page.getByText("Can't reach the backend.")).toBeVisible();
  await expect(page.getByText("This can't load while the backend is unreachable")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/offline-1440.png` });
  await expectAccessible(page);
  await page.setViewportSize({ width: 1024, height: 768 });
  await page.screenshot({ path: `${SHOTS}/offline-1024.png` });

  // The health check runs again and again. Meanwhile the messages stay, and the page itself waits.
  const flicker = await page.evaluate(async () => {
    const end = performance.now() + 7_000;
    while (performance.now() < end) {
      if (document.querySelectorAll("[role=alert]").length !== 2) return true;
      await new Promise((resolve) => requestAnimationFrame(resolve));
    }
    return false;
  });
  expect(flicker).toBe(false);
  const before = requests;
  await page.waitForTimeout(3_500);
  expect(requests).toBe(before);

  await page.route("**/api/v1/health", (route) =>
    route.fulfill({
      json: { version: "1", product_name: "Renamed", sandbox: "ready", tutor: "off" },
    }),
  );
  await page.route("**/api/v1/rapid-fire/topics", (route) =>
    route.fulfill({ json: [{ topic: "graphs", total: 4, due: 0 }] }),
  );
  await expect(page.getByRole("cell", { name: "Graphs" })).toBeVisible({ timeout: 10_000 });
  await expect(page.getByText("Can't reach the backend.")).toBeHidden();
  await expect(page).toHaveTitle("Rapid fire - Renamed");
  // The browser itself logs each refused request.
  expect(log.filter((line) => !line.includes("Failed to load resource"))).toEqual([]);
  log.length = 0;
});

test("loading states appear after a delay", async ({ page }) => {
  await page.route("**/api/v1/**", () => undefined);
  await page.goto(`${OFFLINE}/problems`);
  await expect(page.getByRole("status").getByText("Loading problems")).toBeVisible();
  await expect(page.getByText("Loading problems")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/loading-1440.png` });
  await expectAccessible(page);
});

test("every component is accessible", async ({ page }) => {
  await page.goto(GALLERY);
  await expect(page.locator(".tok-keyword").first()).toBeVisible();
  await expect(page.locator("pre .tok-string")).toHaveCount(1);
  await page.screenshot({ path: `${SHOTS}/gallery-1440.png`, fullPage: true });
  await expectAccessible(page);
  await page.getByRole("button", { name: "Submit" }).focus();
  await expect(page.getByText("Ctrl+Enter")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/tooltip-1440.png` });
});

test("dialogs keep focus, close with Escape and return it", async ({ page }) => {
  await page.goto(GALLERY);
  const opener = page.getByRole("button", { name: "View solutions" }).first();
  await opener.press("Enter");
  await expect(page.getByRole("button", { name: "Cancel" })).toBeFocused();
  await page.screenshot({ path: `${SHOTS}/confirm-1440.png` });
  await expectAccessible(page);
  await page.keyboard.press("Tab");
  await page.keyboard.press("Tab");
  await expect(page.getByRole("button", { name: "Cancel" })).toBeFocused();
  await page.keyboard.press("Escape");
  await expect(opener).toBeFocused();

  await page.getByRole("button", { name: "Open dialog" }).press("Enter");
  await expect(page.getByRole("dialog", { name: "Import data" })).toBeVisible();
  await expect(page.getByRole("textbox", { name: "File name" })).toBeFocused();
  await page.screenshot({ path: `${SHOTS}/dialog-1440.png` });
  await expectAccessible(page);
  await page.keyboard.press("Escape");

  await page.getByRole("button", { name: "Show error toast" }).click();
  await page.getByRole("button", { name: "Show toast" }).click();
  await expect(page.getByRole("button", { name: "Dismiss" })).toHaveCount(2);
  await page.screenshot({ path: `${SHOTS}/toast-1440.png` });
  await expectAccessible(page, { popup: true });
  await page.getByRole("button", { name: "Dismiss" }).first().click();
  await expect(page.getByRole("button", { name: "Dismiss" })).toHaveCount(1);
});

test("split panes resize with the keyboard and the mouse", async ({ page }) => {
  await page.goto(GALLERY);
  const divider = page.getByRole("separator", { name: "Resize statement and editor" });
  await divider.press("ArrowRight");
  await expect(divider).toHaveAttribute("aria-valuenow", "42");
  await divider.press("End");
  await expect(divider).toHaveAttribute("aria-valuenow", "80");
  await divider.press("Enter");
  await expect(divider).toHaveAttribute("aria-valuenow", "40");
  const box = await divider.boundingBox();
  if (!box) throw new Error("The divider has no box.");
  // Start beside the line, inside its 24px target.
  await page.mouse.move(box.x + 8, box.y + 50);
  await page.mouse.down();
  await page.mouse.move(box.x + 200, box.y + 50);
  await page.mouse.up();
  expect(Number(await divider.getAttribute("aria-valuenow"))).toBeGreaterThan(50);
});

test("a long table draws only visible rows and sorts quickly", async ({ page }) => {
  await page.goto(GALLERY);
  const table = page.getByRole("table", { name: "Scores" });
  await expect(table).toHaveAttribute("aria-rowcount", "1201");
  expect(await table.getByRole("row").count()).toBeLessThan(40);
  await table.locator("..").evaluate((element) => {
    element.scrollTop = element.scrollHeight;
  });
  await expect(table.getByText("Problem 1200", { exact: true })).toBeVisible();
  await table.getByRole("button", { name: "Score" }).click();
  await expect(table.getByRole("columnheader", { name: "Score" })).toHaveAttribute(
    "aria-sort",
    "ascending",
  );
  await expect(table.getByText("Problem 1", { exact: true })).toBeVisible();
});
