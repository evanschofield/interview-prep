import { readFileSync } from "node:fs";

import { expect, test } from "vitest";

import { TOPIC_IDS, topicName } from "./topics";

test("every topic in the schema has a name, in the same order", () => {
  const schema = JSON.parse(readFileSync("../schemas/problem.schema.json", "utf8")) as {
    $defs: { topic: { enum: string[] } };
  };
  expect(TOPIC_IDS).toEqual(schema.$defs.topic.enum);
  for (const id of TOPIC_IDS) expect(topicName(id)).not.toBe(id);
  expect(topicName("dp-1d")).toBe("1-D dynamic programming");
});
