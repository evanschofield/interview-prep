import { createReadStream, readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

import type { Plugin } from "vite";

const FONTS = fileURLToPath(
  new URL("node_modules/@excalidraw/excalidraw/dist/prod/fonts", import.meta.url),
);
const BASE = "/excalidraw/fonts/";
const CDN = "https://esm.sh/";

/**
 * Serves Excalidraw's fonts from this app at `/excalidraw/fonts/` and removes its fallback to a public CDN, because the
 * app makes no requests to other hosts. Set `window.EXCALIDRAW_ASSET_PATH = "/excalidraw/"` before importing Excalidraw.
 */
export function excalidrawAssets(): Plugin {
  // Xiaolai is a 13 MB font for Chinese handwriting. Without it, the browser uses a system font for those characters.
  const files = readdirSync(FONTS, { recursive: true, encoding: "utf8" })
    .map((file) => file.replaceAll("\\", "/"))
    .filter((file) => !file.startsWith("Xiaolai") && statSync(join(FONTS, file)).isFile());
  let replaced = false;
  return {
    name: "excalidraw-assets",
    transform(code, id) {
      if (!id.includes("@excalidraw/excalidraw/dist") || !code.includes(CDN)) return null;
      replaced = true;
      // The address is at the start of a template literal.
      return { code: code.replaceAll(CDN, "${window.location.origin}" + BASE), map: null };
    },
    generateBundle(_, bundle) {
      const used = Object.values(bundle).some(
        (chunk) =>
          chunk.type === "chunk" &&
          chunk.moduleIds.some((id) => id.includes("@excalidraw/excalidraw/dist")),
      );
      if (!used) return;
      if (!replaced)
        this.error("Excalidraw changed how it loads fonts. Check that it can't use a CDN.");
      for (const file of files) {
        this.emitFile({
          type: "asset",
          fileName: BASE.slice(1) + file,
          source: readFileSync(join(FONTS, file)),
        });
      }
    },
    configureServer(server) {
      server.middlewares.use((request, response, next) => {
        const path = request.url?.split("?")[0] ?? "";
        const file = path.startsWith(BASE) ? path.slice(BASE.length) : "";
        if (!files.includes(file)) {
          next();
          return;
        }
        response.setHeader("Content-Type", "font/woff2");
        createReadStream(join(FONTS, file)).pipe(response);
      });
    },
  };
}
