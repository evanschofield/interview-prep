import { expect } from "@playwright/test";

import type { Schemas } from "../../../api/client";
import * as fx from "../../../mocks/fixtures";
import {
  answer,
  expectAccessible,
  expectNoSidewaysScroll,
  expectOnlyFailedRequests,
  failure,
  NO_BACKEND,
  SHOTS,
  SIZES,
  test,
} from "./support";

const row = (
  bank: Schemas["Bank"],
  name: string,
  solved: number,
  total: number,
): Schemas["ProgressRow"] => ({
  bank,
  name,
  solved,
  attempted: Math.min(solved + 2, total),
  solutions_viewed: Math.floor(solved / 3),
  total,
});
const progress: Schemas["Progress"] = {
  by_difficulty: [
    row("core", "easy", 21, 40),
    row("core", "medium", 14, 85),
    row("core", "hard", 0, 25),
    row("community", "medium", 3, 900),
  ],
  by_topic: [
    row("core", "arrays-hashing", 9, 14),
    row("core", "trees", 4, 15),
    row("core", "graphs", 0, 13),
    row("core", "heaps", 7, 7),
    row("community", "arrays-hashing", 3, 600),
  ],
  lessons_completed: 12,
  lessons_total: 68,
};

for (const [width, height] of SIZES) {
  test(`home and progress look right at ${String(width)}px`, async ({ page }) => {
    const shot = (name: string) =>
      page.screenshot({ path: `${SHOTS}/${name}-${String(width)}.png` });
    await page.setViewportSize({ width, height });
    await answer(page, { "GET /home": fx.home, "GET /progress": progress });
    await page.goto(NO_BACKEND);
    await expect(page.getByRole("link", { name: "Continue" })).toBeVisible();
    await shot("home");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
    await page.goto(`${NO_BACKEND}/progress`);
    await expect(page.getByRole("row", { name: /^Easy 21 of 40/ })).toBeVisible();
    await shot("progress");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
  });
}

test("a first visit says where to start", async ({ page }) => {
  await answer(page, { "GET /home": { ...fx.home, continue: null, reviews_due: 0 } });
  await page.goto(NO_BACKEND);
  await expect(page.getByText("Read a lesson, or start with the problem below")).toBeVisible();
  await expect(page.getByText("Nothing is due")).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/home-first-1440.png` });
  await expectAccessible(page);
});

test("without anything to suggest, home still leads somewhere", async ({ page }) => {
  await answer(page, {
    "GET /home": { continue: null, reviews_due: 1, suggested_problem: null },
  });
  await page.goto(NO_BACKEND);
  await expect(page.getByText("There is no suggestion right now")).toBeVisible();
  await expect(page.getByText("1 question", { exact: true })).toBeVisible();
  await expect(page.getByRole("link", { name: "Open rapid fire" })).toHaveAttribute(
    "href",
    "/rapid-fire#due",
  );
});

test("progress links to the problems it counts", async ({ page }) => {
  await answer(page, { "GET /progress": progress, "GET /problems": [] });
  await page.goto(`${NO_BACKEND}/progress`);
  const core = page.getByRole("region", { name: "Core problems" });
  await core.getByRole("button", { name: "Solved" }).click();
  await expect(core.getByRole("table").last().getByRole("row").nth(1)).toContainText("0 of 13");
  await core.getByRole("link", { name: "Graphs" }).click();
  await expect(page).toHaveURL(/\/problems\?.*topic=graphs/);
  await expect(page).toHaveURL(/bank=core/);
});

test("home and progress explain errors and an unreachable backend", async ({ page, log }) => {
  await answer(page, {
    "GET /home": failure(500, "internal", "The database is locked."),
    "GET /progress": { by_topic: [], by_difficulty: [], lessons_completed: 0, lessons_total: 0 },
  });
  await page.goto(NO_BACKEND);
  await expect(page.getByRole("alert")).toContainText("The database is locked.");
  await page.screenshot({ path: `${SHOTS}/home-error-1440.png` });
  await page.goto(`${NO_BACKEND}/progress`);
  await expect(page.getByText("No problems are installed.")).toBeVisible();
  await page.unrouteAll();
  await answer(page, {});
  for (const path of ["", "/progress"]) {
    await page.goto(NO_BACKEND + path);
    await expect(page.getByText("This can't load while the backend is unreachable")).toBeVisible();
  }
  expectOnlyFailedRequests(log);
});
