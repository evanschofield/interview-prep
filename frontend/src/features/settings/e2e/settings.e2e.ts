import { expect, type Page } from "@playwright/test";

import type { Schemas } from "../../../api/client";
import * as fx from "../../../mocks/fixtures";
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

const models = { hardware: fx.hardware, recommended_tier: "12gb", tiers: fx.tiers };

/** Keeps the settings like the backend does, and records every change. */
async function open(page: Page, answers: Record<string, Answer> = {}) {
  let settings: Schemas["Settings"] = fx.settings;
  const changes: unknown[] = [];
  await answer(page, {
    "GET /settings": (route) => route.fulfill({ json: settings }),
    "PATCH /settings": (route) => {
      const change = route.request().postDataJSON() as Partial<Schemas["Settings"]>;
      changes.push(change);
      settings = { ...settings, ...change };
      return route.fulfill({ json: settings });
    },
    "GET /models": models,
    ...answers,
  });
  await page.goto(`${NO_BACKEND}/settings`);
  await expect(page.getByRole("heading", { name: "Your data" })).toBeVisible();
  return changes;
}

for (const [width, height] of SIZES) {
  test(`settings look right at ${String(width)}px`, async ({ page }) => {
    const shot = (name: string) =>
      page.screenshot({ path: `${SHOTS}/${name}-${String(width)}.png` });
    await page.setViewportSize({ width, height });
    await open(page);
    await expect(page.getByText("In use: Gemma 4 12B")).toBeVisible();
    await shot("settings");
    await expectAccessible(page);
    await expectNoSidewaysScroll(page);
    await page.getByRole("button", { name: "Erase all data" }).scrollIntoViewIfNeeded();
    await shot("settings-end");
  });
}

test("each change sends only its own field", async ({ page }) => {
  const changes = await open(page);
  const pick = async (label: string, option: string) => {
    await page.getByRole("combobox", { name: label }).click();
    await page.getByRole("option", { name: option, exact: true }).click();
  };
  await pick("Default language", "Java");
  await announced(page, "Saved.");
  await pick("Font size", "16 px");
  await page.getByRole("switch", { name: "Vim keybindings" }).click();
  await page.getByRole("switch", { name: "Timer" }).click();
  await pick("Model", "Qwen3.5 4B, 2.7 GB");
  await expect(page.getByText("This model isn't downloaded yet")).toBeVisible();
  await pick("Model", "Recommended for this computer (Gemma 4 12B)");
  await pick("Free the memory when idle", "Never");
  await page.getByRole("switch", { name: "Tutor" }).click();
  await expect
    .poll(() => changes)
    .toEqual([
      { default_language: "java" },
      { editor_font_size: 16 },
      { vim_mode: !fx.settings.vim_mode },
      { show_timer: !fx.settings.show_timer },
      { tutor_tier: "small" },
      { tutor_tier: null },
      { tutor_idle_minutes: 0 },
      { tutor_enabled: !fx.settings.tutor_enabled },
    ]);
  await page.reload();
  await expect(page.getByRole("combobox", { name: "Default language" })).toHaveText("Java");
  await expect(page.getByRole("combobox", { name: "Font size" })).toHaveText("16 px");
});

test("a change that fails goes back and says so", async ({ page, log }) => {
  await open(page, { "PATCH /settings": failure(500, "internal", "The disk is full.") });
  const vim = page.getByRole("switch", { name: "Vim keybindings" });
  const before = await vim.getAttribute("aria-checked");
  await vim.click();
  await expect(page.getByText("Can't save this setting. The disk is full.").first()).toBeVisible();
  await expect(vim).toHaveAttribute("aria-checked", before ?? "");
  expectOnlyFailedRequests(log);
});

test("the server address is checked by the backend and can be reset", async ({ page, log }) => {
  let settings = fx.settings;
  await open(page, {
    "GET /settings": (route) => route.fulfill({ json: settings }),
    "PATCH /settings": (route) => {
      const change = route.request().postDataJSON() as Partial<Schemas["Settings"]>;
      if (change.tutor_endpoint?.includes("example.com"))
        return failure(
          400,
          "invalid_endpoint",
          "The model server must be on this computer.",
        )(route);
      settings = { ...settings, ...change };
      return route.fulfill({ json: settings });
    },
  });
  const field = page.getByRole("textbox", { name: "Your own model server (optional)" });
  const save = page.getByRole("button", { name: "Save address" });
  await expect(save).toBeDisabled();
  await field.fill("https://example.com/v1");
  await save.click();
  await expect(page.getByText("The model server must be on this computer.")).toBeVisible();
  await expect(field).toHaveAttribute("aria-invalid", "true");
  await page.screenshot({ path: `${SHOTS}/settings-address-1440.png` });
  await expectAccessible(page);
  expectOnlyFailedRequests(log);

  await field.fill("http://localhost:11434/v1");
  await page.keyboard.press("Enter");
  await expect(page.getByText("The tutor uses your own server")).toBeVisible();
  await expect(page.getByRole("combobox", { name: "Model" })).toHaveCount(0);
  await page.getByRole("button", { name: "Use the built-in server" }).click();
  await expect(field).toHaveValue("");
  await expect(page.getByRole("combobox", { name: "Model" })).toBeVisible();
  expect(settings.tutor_endpoint).toBeNull();
});

test("a model downloads, pauses and finishes", async ({ page }) => {
  let tiers = fx.tiers;
  const set = (change: Partial<Schemas["ModelTier"]>) => {
    tiers = tiers.map((tier) => (tier.id === "8gb" ? { ...tier, ...change } : tier));
  };
  await open(page, {
    "GET /models": (route) => {
      const current = tiers.find(({ id }) => id === "8gb");
      if (current?.state === "downloading")
        set({ downloaded_bytes: current.downloaded_bytes + 900_000_000 });
      return route.fulfill({ json: { ...models, tiers } });
    },
    "POST /models/8gb/download": (route) => {
      set({ state: "downloading" });
      return route.fulfill({ status: 202 });
    },
    "DELETE /models/8gb/download": (route) => {
      set({ state: "paused" });
      return route.fulfill({ status: 204 });
    },
  });
  await page.getByRole("button", { name: "Resume: Qwen3.5 9B" }).click();
  await expect(page.getByText("Downloading, 3.0 GB of 5.7 GB")).toBeVisible();
  await expect(page.getByRole("progressbar", { name: "Download of Qwen3.5 9B" })).toBeVisible();
  await page.getByRole("progressbar").first().scrollIntoViewIfNeeded();
  await page.screenshot({ path: `${SHOTS}/settings-download-1440.png` });
  await expectAccessible(page);
  await page.getByRole("button", { name: "Pause: Qwen3.5 9B" }).click();
  await expect(page.getByText(/^Paused/)).toBeVisible();
  await page.getByRole("button", { name: "Resume: Qwen3.5 9B" }).click();
  await expect(page.getByText(/^Downloading/)).toBeVisible();
  set({ state: "verifying" });
  await expect(page.getByText("Checking the file")).toBeVisible();
  set({ state: "ready" });
  await announced(page, "Qwen3.5 9B is downloaded.");
});

test("data can be exported and imported", async ({ page, log }) => {
  const file = { format_version: 1, exported_at: Date.UTC(2026, 0, 15), tables: { drafts: [] } };
  const imported: unknown[] = [];
  let refuse = true;
  await open(page, {
    "GET /data/export": file,
    "POST /data/import": (route) => {
      if (refuse) return failure(400, "invalid_import", "This file doesn't match.")(route);
      imported.push(route.request().postDataJSON());
      return route.fulfill({ status: 204 });
    },
  });
  const download = page.waitForEvent("download");
  await page.getByRole("button", { name: "Export" }).click();
  expect((await download).suggestedFilename()).toBe("interview-prep-2026-01-15.json");

  const choose = async (text: string) => {
    const chooser = page.waitForEvent("filechooser");
    await page.getByRole("button", { name: "Import" }).click();
    const buffer = Buffer.from(text);
    await (await chooser).setFiles({ name: "mine.json", mimeType: "application/json", buffer });
  };
  await choose("not json");
  await expect(page.getByText("Can't use mine.json. This isn't an export file.")).toBeVisible();

  await choose(JSON.stringify(file));
  await expect(page.getByRole("alertdialog")).toContainText("mine.json was exported on");
  await page.screenshot({ path: `${SHOTS}/settings-import-1440.png` });
  await expectAccessible(page, { popup: true });
  await page.getByRole("button", { name: "Replace my data" }).click();
  await expect(page.getByText("Nothing was imported. This file doesn't match.")).toBeVisible();
  expectOnlyFailedRequests(log);
  refuse = false;
  await choose(JSON.stringify(file));
  await page.getByRole("button", { name: "Replace my data" }).click();
  await expect(page.getByText("Your data is imported.")).toBeVisible();
  expect(imported).toEqual([file]);
});

test("erasing needs the typed word", async ({ page }) => {
  const bodies: unknown[] = [];
  await open(page, {
    "POST /data/erase": (route) => {
      bodies.push(route.request().postDataJSON());
      return route.fulfill({ status: 204 });
    },
  });
  await page.evaluate(() => {
    localStorage.setItem("lesson-language", "java");
  });
  await page.getByRole("button", { name: "Erase all data" }).click();
  const field = page.getByRole("textbox", { name: 'Type "erase" to confirm' });
  await expect(field).toBeFocused();
  const erase = page.getByRole("button", { name: "Erase everything" });
  await expect(erase).toBeDisabled();
  await page.keyboard.type("eras");
  await page.keyboard.press("Enter");
  await expect(erase).toBeDisabled();
  await page.screenshot({ path: `${SHOTS}/settings-erase-1440.png` });
  await expectAccessible(page, { popup: true });
  expect(bodies).toEqual([]);
  await page.keyboard.type("e");
  await erase.click();
  await expect(page.getByText("All your data is erased.")).toBeVisible();
  expect(bodies).toEqual([{ confirm: "erase" }]);
  expect(await page.evaluate(() => localStorage.getItem("lesson-language"))).toBeNull();
});

test("settings explain an unreachable backend and a missing model list", async ({ page, log }) => {
  await open(page, {
    "GET /models": failure(500, "internal", "Can't read the hardware."),
    "GET /tutor/status": { state: "off", queue_length: 0 },
  });
  await expect(page.getByRole("alert")).toContainText("Can't read the hardware.");
  await expect(page.getByText("The tutor is off, so no model is in use.")).toBeVisible();
  await page.unrouteAll();
  await answer(page, { "GET /settings": failure(502, "", "") });
  await page.goto(`${NO_BACKEND}/settings`);
  await expect(page.getByRole("alert").first()).toBeVisible();
  await page.screenshot({ path: `${SHOTS}/settings-error-1440.png` });
  expectOnlyFailedRequests(log);
});
