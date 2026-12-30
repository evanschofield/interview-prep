import { readFileSync } from "node:fs";

import { expect, test } from "vitest";
import { parse } from "yaml";

import { api } from "../api/client";
import { handlers } from "./handlers";

test("every operation in the contract has exactly one mock", () => {
  const spec = parse(readFileSync("../api/openapi.yaml", "utf8")) as {
    paths: Record<string, Record<string, unknown>>;
  };
  const operations = Object.entries(spec.paths).flatMap(([path, item]) =>
    Object.keys(item)
      .filter((key) => key !== "parameters")
      .map((method) => `${method.toUpperCase()} */api/v1${path.replace(/\{(\w+)\}/g, ":$1")}`),
  );
  const mocked = handlers.map((h) => `${String(h.info.method)} ${String(h.info.path)}`);
  expect(mocked.toSorted()).toEqual(operations.toSorted());
});

test("solutions stay locked until they are revealed", async () => {
  const params = { path: { slug: "shortest-return" } };
  const locked = await api.GET("/problems/{slug}/solutions", { params });
  expect(locked.error?.code).toBe("solutions_locked");
  await api.POST("/problems/{slug}/solutions/reveal", { params });
  const open = await api.GET("/problems/{slug}/solutions", { params });
  expect(open.data).toHaveLength(2);
});

test("chat streams server-sent events", async () => {
  const { data } = await api.POST("/tutor/chat", {
    body: { page: { page_type: "app", page_id: "app" }, message: "Hello", retry: false },
    parseAs: "text",
  });
  expect(data).toMatch(/^event: delta\n/);
  expect(data).toMatch(/event: done\ndata: \{"message_id":\d+\}\n\n$/);
});
