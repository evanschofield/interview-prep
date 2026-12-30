import { expect, test } from "vitest";

import { createEventParser, readTutorEvents, type TutorEvent } from "./events";

const encoder = new TextEncoder();

function parseChunks(...chunks: string[]) {
  const parse = createEventParser();
  return chunks.flatMap((chunk) => parse(chunk));
}

function streamOf(bytes: Uint8Array, size: number, onCancel?: () => void) {
  let offset = 0;
  return new ReadableStream<Uint8Array>({
    pull(controller) {
      if (offset >= bytes.length) {
        controller.close();
        return;
      }
      controller.enqueue(bytes.slice(offset, offset + size));
      offset += size;
    },
    ...(onCancel ? { cancel: onCancel } : {}),
  });
}

async function read(text: string, size = Infinity) {
  const events: TutorEvent[] = [];
  for await (const event of readTutorEvents(streamOf(encoder.encode(text), size)))
    events.push(event);
  return events;
}

const REPLY = [
  'event: queued\ndata: {"position":2}\n\n',
  'event: delta\ndata: {"text":"caf\u00e9 \u4f60\u597d \ud83d\ude80"}\n\n',
  'event: replace\ndata: {"text":"line\\nbreak"}\n\n',
  'event: done\ndata: {"message_id":12}\n\n',
].join("");
const EVENTS = [
  { type: "queued", position: 2 },
  { type: "delta", text: "caf\u00e9 \u4f60\u597d \ud83d\ude80" },
  { type: "replace", text: "line\nbreak" },
  { type: "done", messageId: 12 },
];

const ENDINGS = [
  ["LF", "\n"],
  ["CRLF", "\r\n"],
  ["CR", "\r"],
] as const;

for (const [name, ending] of ENDINGS) {
  const wire = REPLY.replaceAll("\n", ending);
  test(`reads ${name} line endings in chunks of any size`, async () => {
    // One byte at a time splits every character, every CRLF and every field.
    for (const size of [1, 2, 3, 5, 7, 64, Infinity])
      expect(await read(wire, size)).toEqual(EVENTS);
  });
  test(`reads ${name} line endings split at every position`, () => {
    const whole = parseChunks(wire);
    for (let i = 0; i <= wire.length; i++)
      expect(parseChunks(wire.slice(0, i), wire.slice(i))).toEqual(whole);
  });
}

test("a CR at the end of a chunk ends the line without waiting for more", () => {
  const parse = createEventParser();
  expect(parse("data: a\r\n\r")).toEqual([{ name: "message", data: "a" }]);
  expect(parse("")).toEqual([]);
  // This LF belongs to the CR before it, so it isn't another blank line.
  expect(parse("\ndata: b\r\n\r\n")).toEqual([{ name: "message", data: "b" }]);
});

test("follows the rules for fields", () => {
  expect(parseChunks("data: a\ndata:b\ndata:  c\ndata\n\n")).toEqual([
    { name: "message", data: "a\nb\n c\n" },
  ]);
  expect(parseChunks(": comment\nid: 1\nretry: 5\nevent: x\ndata: a:b\n\n")).toEqual([
    { name: "x", data: "a:b" },
  ]);
  // An event without data isn't sent, and its name doesn't leak into the next one.
  expect(parseChunks("event: x\n\ndata: a\n\n")).toEqual([{ name: "message", data: "a" }]);
});

test("an event without its blank line is dropped", async () => {
  expect(
    await read('event: delta\ndata: {"text":"a"}\n\nevent: delta\ndata: {"text":"b"}\n'),
  ).toEqual([{ type: "delta", text: "a" }]);
  expect(await read("")).toEqual([]);
});

test("ignores a byte order mark and events that it doesn't know", async () => {
  expect(
    await read(
      '\ufeffevent: ping\ndata: not json\n\nevent: delta\ndata: {"text":"a","extra":1}\n\n',
    ),
  ).toEqual([{ type: "delta", text: "a" }]);
});

test("reads an error event", async () => {
  expect(
    await read('event: error\ndata: {"code":"tutor_unavailable","message":"No."}\n\n'),
  ).toEqual([{ type: "error", error: { code: "tutor_unavailable", message: "No." } }]);
});

test.each([
  'event: delta\ndata: {"text":1}\n\n',
  "event: done\ndata: null\n\n",
  "event: delta\ndata: {\n\n",
])("refuses a known event with wrong data", async (text) => {
  await expect(read(text)).rejects.toThrow();
});

test("leaving the loop closes the stream", async () => {
  let canceled = false;
  const stream = streamOf(encoder.encode(REPLY), 40, () => {
    canceled = true;
  });
  for await (const event of readTutorEvents(stream)) if (event.type === "queued") break;
  expect(canceled).toBe(true);
});
