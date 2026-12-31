import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

import app from "../config/app.json" with { type: "json" };
import { excalidrawAssets } from "./excalidraw";

export default defineConfig(({ mode }) => ({
  plugins: [
    react(),
    tailwindcss(),
    excalidrawAssets(),
    {
      name: "product-name",
      transformIndexHtml: (html) => html.replaceAll("%PRODUCT_NAME%", app.product_name),
    },
  ],
  // The mock service worker is served only in mock mode, so it can never ship in a build.
  publicDir: mode === "mock" ? "public-mock" : "public",
  server: {
    host: "127.0.0.1",
    port: 5173,
    strictPort: true,
    fs: { allow: [".."] },
    ...(mode === "mock" ? {} : { proxy: { "/api": "http://127.0.0.1:8080" } }),
  },
  // Vite finds the canvas only when a page first opens it, and then reloads that page.
  optimizeDeps: { include: ["@excalidraw/excalidraw"] },
  test: {
    environment: "jsdom",
    // Tests that type into the page take seconds in jsdom. The default of 5 s fails at random on a busy computer.
    testTimeout: 20_000,
    setupFiles: ["src/test-setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
  },
}));
