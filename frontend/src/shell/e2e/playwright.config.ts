import { defineConfig } from "@playwright/test";

const frontend = new URL("../../../", import.meta.url).pathname.replace(/^\/([A-Z]:)/, "$1");

// Two servers: one with the mock API, and one without a backend to test the offline states.
export default defineConfig({
  testDir: "../..",
  testMatch: "**/e2e/*.e2e.ts",
  outputDir: "../../../../test-results/e2e",
  fullyParallel: true,
  workers: 4,
  reporter: "list",
  use: { baseURL: "http://127.0.0.1:5174", viewport: { width: 1440, height: 900 } },
  // Tests that measure time run last, one at a time, because parallel tests slow them down.
  // To run only those, add `--project=speed --no-deps`.
  projects: [
    { name: "pages", grepInvert: /@speed/ },
    { name: "speed", grep: /@speed/, dependencies: ["pages"], workers: 1 },
  ],
  webServer: [
    {
      command: "npm run dev:mock -- --port 5174",
      url: "http://127.0.0.1:5174",
      cwd: frontend,
    },
    { command: "npm run dev -- --port 5175", url: "http://127.0.0.1:5175", cwd: frontend },
  ],
});
