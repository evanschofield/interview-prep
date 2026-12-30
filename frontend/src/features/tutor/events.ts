import type { Schemas } from "../../api/client";

/** One event of a reply, as described for `/tutor/chat` in the API contract. */
export type TutorEvent =
  | { type: "queued"; position: number }
  | { type: "delta"; text: string }
  | { type: "replace"; text: string }
  | { type: "done"; messageId: number }
  | { type: "error"; error: Schemas["Error"] };

interface ServerSentEvent {
  name: string;
  data: string;
}

/**
 * Creates a parser for the server-sent events format. Pass it text in chunks of any size, and it returns the events
 * that each chunk completes. An event without its closing blank line is never returned, as the format requires.
 */
export function createEventParser(): (chunk: string) => ServerSentEvent[] {
  let rest = "";
  let endedWithCr = false;
  let name = "";
  let data: string[] = [];

  return (chunk) => {
    if (chunk === "") return [];
    // A chunk can end between the two characters of a CRLF. The CR already ended its line.
    const text = endedWithCr && chunk.startsWith("\n") ? chunk.slice(1) : chunk;
    endedWithCr = chunk.endsWith("\r");
    const lines = (rest + text).split(/\r\n|\r|\n/);
    rest = lines.pop() ?? "";

    const events: ServerSentEvent[] = [];
    for (const line of lines) {
      if (line === "") {
        if (data.length > 0) events.push({ name: name || "message", data: data.join("\n") });
        name = "";
        data = [];
        continue;
      }
      const colon = line.indexOf(":");
      const field = colon === -1 ? line : line.slice(0, colon);
      const value = colon === -1 ? "" : line.slice(colon + 1).replace(/^ /, "");
      if (field === "event") name = value;
      else if (field === "data") data.push(value);
    }
    return events;
  };
}

/** Checks an event against the contract. Returns undefined for a name that the contract doesn't have. */
function toTutorEvent({ name, data }: ServerSentEvent): TutorEvent | undefined {
  if (!["queued", "delta", "replace", "done", "error"].includes(name)) return undefined;
  const value = JSON.parse(data) as Record<string, unknown> | null;
  const { position, text, message_id, code, message } = value ?? {};
  if (name === "queued" && typeof position === "number") return { type: name, position };
  if ((name === "delta" || name === "replace") && typeof text === "string")
    return { type: name, text };
  if (name === "done" && typeof message_id === "number")
    return { type: name, messageId: message_id };
  if (name === "error" && typeof code === "string" && typeof message === "string")
    return { type: name, error: { code, message } };
  throw new Error(`The "${name}" event doesn't match the contract.`);
}

/** Reads the events of a reply. Leaving the loop early closes the stream. */
export async function* readTutorEvents(
  stream: ReadableStream<Uint8Array>,
): AsyncGenerator<TutorEvent, void> {
  const reader = stream.getReader();
  // Keeps the first bytes of a character that continues in the next chunk.
  const decoder = new TextDecoder();
  const parse = createEventParser();
  try {
    for (;;) {
      const { done, value } = await reader.read();
      if (done) return;
      for (const raw of parse(decoder.decode(value, { stream: true }))) {
        const event = toTutorEvent(raw);
        if (event) yield event;
      }
    }
  } finally {
    // Fails when the stream already broke, and then there is nothing to close.
    await reader.cancel().catch(() => undefined);
  }
}
