import { delay, http, HttpResponse } from "msw";

import lessonSource from "../../../content/lessons/data-structures/hash-tables.md?raw";
import type { Schemas } from "../api/client";
import { emptyCodingState, helpFor, problemFor, runFor, submitFor } from "./coding";
import * as fx from "./fixtures";

const BASE = "*/api/v1";

const initial = () => ({
  settings: fx.settings,
  coding: emptyCodingState(),
  conversations: { ...fx.conversations },
  tutor: "ready" as Schemas["TutorStatus"]["state"],
  attempt: null as Schemas["DesignAttempt"] | null,
  marks: {} as Schemas["RubricMarks"],
  reviewed: false,
  nextItem: 0,
});
let state = initial();

/** Restores the mock backend to its starting state. */
export function resetMockState(): void {
  state = initial();
}

// Typed as never so that a handler can return either its own body or an error.
const error = (status: number, code: string, message: string) =>
  HttpResponse.json<Schemas["Error"]>({ code, message }, { status }) as HttpResponse<never>;
const noContent = () => new HttpResponse(null, { status: 204 });
const notFound = () => error(404, "not_found", "Nothing has that name.");

/** Real servers take a moment. Put `mock:slow` in the code to wait long enough to see the slow states. */
const work = (code: string) =>
  import.meta.env.MODE === "mock" ? delay(code.includes("mock:slow") ? 6_000 : 250) : undefined;

/** Put one of these words in the code to make the request itself fail. */
function requestFailure(code: string) {
  if (code.includes("mock:sandbox_unavailable"))
    return error(
      503,
      "sandbox_unavailable",
      "The sandbox isn't running. Check that Docker is running.",
    );
  if (code.includes("mock:offline")) return new HttpResponse(null, { status: 502 });
  return undefined;
}

/**
 * Put these words in a message to the tutor. They can be combined, such as "mock:queued mock:slow".
 *
 * | Word | Does |
 * |---|---|
 * | `mock:queued` | Waits in the queue at position 2, then 1 |
 * | `mock:slow` | Sends a word every 300 ms |
 * | `mock:long` | Sends a long reply with code and a table as fast as possible |
 * | `mock:replace` | Withdraws the first text and sends another |
 * | `mock:error` | Ends with an `error` event after some text |
 * | `mock:dropped` | Closes the connection after some text, without `done` |
 * | `mock:busy` | Refuses the message with 429, and doesn't save it |
 * | `mock:loading`, `mock:unloaded`, `mock:unavailable` | Answers, and changes the status until a reload |
 * | `mock:off` | Turns the tutor off in the settings and refuses the message |
 */
const has = (message: string, word: string) => message.includes(`mock:${word}`);

const conversationKey = (params: Record<string, unknown>) =>
  `${String(params["page_type"])}/${String(params["page_id"])}`;

function saveMessage(key: string, role: Schemas["ChatMessage"]["role"], content: string): number {
  const all = Object.values(state.conversations).flat();
  const id = Math.max(10, ...all.map((message) => message.id)) + 1;
  const message = { id, role, content, created_at: Date.now() };
  state.conversations[key] = [...(state.conversations[key] ?? []), message];
  return id;
}

/** Streams a reply. `save` runs only when the whole reply was sent, like in the backend. */
function eventStream(text: string, save: () => number, message = "") {
  const encoder = new TextEncoder();
  const pace = import.meta.env.MODE === "mock" ? 40 : 0;
  let canceled = false;
  const stream = new ReadableStream<Uint8Array>({
    async start(controller) {
      const send = async (event: string, data: unknown, wait = pace) => {
        if (canceled) return;
        controller.enqueue(encoder.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`));
        await delay(wait);
      };
      const sendWords = async (words: string) => {
        const wait = has(message, "long") ? 1 : has(message, "slow") ? 300 : pace;
        for (const word of words.split(/(?<= )/)) await send("delta", { text: word }, wait);
      };
      if (has(message, "queued"))
        for (const position of [2, 1]) await send("queued", { position }, pace * 40);
      if (has(message, "replace")) {
        await sendWords("Store each plate in a map and");
        await send("replace", { text: "" }, 0);
      }
      const cut = has(message, "error") || has(message, "dropped");
      await sendWords(cut ? text.slice(0, 40) : text);
      if (canceled) return;
      if (has(message, "error"))
        await send("error", {
          code: "tutor_unavailable",
          message: "The tutor can't answer right now.",
        });
      else if (!cut) await send("done", { message_id: save() }, 0);
      controller.close();
    },
    cancel() {
      canceled = true;
    },
  });
  return new HttpResponse(stream, { headers: { "Content-Type": "text/event-stream" } });
}

const review = (): Schemas["DesignReview"] => ({
  ...fx.designReview,
  notes: state.attempt?.notes ?? fx.emptyStages,
  canvas: state.attempt?.canvas ?? null,
  marks: state.marks,
});

/** One handler for every operation in api/openapi.yaml. */
export const handlers = [
  http.get(`${BASE}/health`, () => HttpResponse.json(fx.health)),
  http.get(`${BASE}/settings`, () => HttpResponse.json(state.settings)),
  http.patch(`${BASE}/settings`, async ({ request }) => {
    const change = (await request.json()) as Schemas["SettingsChange"];
    state.settings = { ...state.settings, ...change };
    return HttpResponse.json(state.settings);
  }),
  http.get(`${BASE}/data/export`, () =>
    HttpResponse.json<Schemas["DataExport"]>({
      format_version: 1,
      exported_at: Date.now(),
      tables: {},
    }),
  ),
  http.post(`${BASE}/data/import`, noContent),
  http.post(`${BASE}/data/erase`, () => {
    resetMockState();
    return noContent();
  }),

  http.get(`${BASE}/problems`, () =>
    HttpResponse.json(
      fx.problems.map((summary) => ({ ...summary, ...state.coding.progress[summary.slug] })),
    ),
  ),
  http.get(`${BASE}/problems/:slug`, ({ params }) => {
    const problem = problemFor(state.coding, String(params["slug"]));
    return problem ? HttpResponse.json(problem) : notFound();
  }),
  http.put(`${BASE}/problems/:slug/drafts/:language`, async ({ params, request }) => {
    const { code } = (await request.json()) as { code: string };
    if (code.includes("mock:save_error")) return error(500, "internal", "The disk is full.");
    const slug = String(params["slug"]);
    state.coding.drafts[slug] = {
      ...state.coding.drafts[slug],
      [params["language"] as Schemas["Language"]]: code,
    };
    return noContent();
  }),
  http.delete(`${BASE}/problems/:slug/drafts/:language`, ({ params }) => {
    const drafts = state.coding.drafts[String(params["slug"])];
    if (drafts) Reflect.deleteProperty(drafts, String(params["language"]));
    return noContent();
  }),
  http.post(`${BASE}/problems/:slug/run`, async ({ request }) => {
    const { code, custom_inputs } = (await request.json()) as Schemas["RunRequest"];
    await work(code);
    return requestFailure(code) ?? HttpResponse.json(runFor(code, custom_inputs));
  }),
  http.get(`${BASE}/problems/:slug/submissions`, ({ params }) =>
    HttpResponse.json(state.coding.submissions[String(params["slug"])] ?? []),
  ),
  http.post(`${BASE}/problems/:slug/submissions`, async ({ params, request }) => {
    const body = (await request.json()) as Schemas["CodeRequest"];
    await work(body.code);
    return (
      requestFailure(body.code) ??
      HttpResponse.json(submitFor(state.coding, String(params["slug"]), body))
    );
  }),
  http.get(`${BASE}/problems/:slug/solutions`, ({ params }) => {
    const problem = problemFor(state.coding, String(params["slug"]));
    if (!problem) return notFound();
    if (!problem.solutions_viewed)
      return error(403, "solutions_locked", "Confirm that you want to view the solutions first.");
    return HttpResponse.json(
      problem.bank === "core"
        ? fx.solutions
        : fx.solutions.map(({ code, ...rest }) => ({
            ...rest,
            code: code.python ? { python: code.python } : {},
          })),
    );
  }),
  http.post(`${BASE}/problems/:slug/solutions/reveal`, ({ params }) => {
    const slug = String(params["slug"]);
    state.coding.progress[slug] = { ...state.coding.progress[slug], solutions_viewed: true };
    return noContent();
  }),
  http.post(`${BASE}/snippets/run`, () =>
    HttpResponse.json<Schemas["SnippetResult"]>({
      status: "ok",
      stdout: "sugar\n",
      stderr: "",
      time_ms: 12,
    }),
  ),

  http.post(`${BASE}/problems/:slug/help`, async ({ params, request }) => {
    const body = (await request.json()) as { code: string; more_help: boolean };
    await work(body.code);
    return (
      requestFailure(body.code) ??
      HttpResponse.json(helpFor(state.coding, String(params["slug"]), body))
    );
  }),
  http.get(`${BASE}/tutor/status`, () =>
    HttpResponse.json<Schemas["TutorStatus"]>(
      state.settings.tutor_enabled
        ? { state: state.tutor, model_name: "Gemma 4 12B", queue_length: 0 }
        : { state: "off", queue_length: 0 },
    ),
  ),
  http.post(`${BASE}/tutor/warm`, () => new HttpResponse(null, { status: 202 })),
  http.post(`${BASE}/tutor/chat`, async ({ request }) => {
    const body = (await request.json()) as Schemas["ChatRequest"];
    const key = conversationKey(body.page);
    const saved = state.conversations[key] ?? [];
    const lastQuestion = saved.findLast(({ role }) => role === "user");
    const retry = body.retry && lastQuestion !== undefined;
    const message = retry ? lastQuestion.content : body.message;
    if (has(message, "off")) state.settings = { ...state.settings, tutor_enabled: false };
    if (!state.settings.tutor_enabled)
      return error(503, "tutor_off", "The tutor is turned off. You can turn it on in Settings.");
    if (has(message, "busy"))
      return error(429, "tutor_busy", "The tutor has too many questions waiting. Try again soon.");
    for (const status of ["loading", "unloaded", "unavailable"] as const)
      if (has(message, status)) state.tutor = status;
    if (!retry) saveMessage(key, "user", message);
    const reply = has(message, "long") ? fx.longReply : (fx.replies[body.page.page_type] ?? "");
    return eventStream(
      reply,
      () => {
        if (retry)
          state.conversations[key] = (state.conversations[key] ?? []).filter(
            ({ id }) => id <= lastQuestion.id,
          );
        return saveMessage(key, "assistant", reply);
      },
      message,
    );
  }),
  http.get(`${BASE}/tutor/conversations/:page_type/:page_id`, ({ params }) =>
    HttpResponse.json(state.conversations[conversationKey(params)] ?? []),
  ),
  http.delete(`${BASE}/tutor/conversations/:page_type/:page_id`, ({ params }) => {
    state.conversations[conversationKey(params)] = [];
    return noContent();
  }),
  http.get(`${BASE}/models`, () =>
    HttpResponse.json({ hardware: fx.hardware, recommended_tier: "12gb", tiers: fx.tiers }),
  ),
  http.post(`${BASE}/models/:tier/download`, () => new HttpResponse(null, { status: 202 })),
  http.delete(`${BASE}/models/:tier/download`, noContent),

  http.get(`${BASE}/lessons`, () => HttpResponse.json(fx.lessons)),
  http.get(`${BASE}/lessons/:slug`, ({ params }) =>
    params["slug"] === fx.lesson.slug
      ? HttpResponse.json<Schemas["Lesson"]>({
          ...fx.lesson,
          body: lessonSource.replace(/^---\r?\n[\s\S]*?\r?\n---\r?\n/, ""),
        })
      : notFound(),
  ),
  http.put(`${BASE}/lessons/:slug/completion`, noContent),
  http.get(`${BASE}/search`, ({ request }) => {
    const q = (new URL(request.url).searchParams.get("q") ?? "").toLowerCase();
    return HttpResponse.json(
      fx.searchResults.filter((r) => `${r.title} ${r.snippet}`.toLowerCase().includes(q)),
    );
  }),

  http.get(`${BASE}/rapid-fire/topics`, () =>
    HttpResponse.json([{ topic: "hash-tables", total: fx.rapidFire.length, due: 1 }]),
  ),
  http.post(`${BASE}/rapid-fire/next`, () => {
    const entry = fx.rapidFire[state.nextItem++ % fx.rapidFire.length];
    return entry
      ? HttpResponse.json(entry.item)
      : error(404, "no_questions", "No questions match.");
  }),
  http.post(`${BASE}/rapid-fire/items/:item_id/answer`, async ({ params, request }) => {
    const entry = fx.rapidFire.find((e) => e.item.item_id === Number(params["item_id"]));
    if (!entry) return notFound();
    const body = (await request.json()) as { option?: number; self_correct?: boolean };
    const correctOption = entry.item.options?.indexOf(entry.answer);
    return HttpResponse.json({
      correct:
        correctOption === undefined ? (body.self_correct ?? null) : body.option === correctOption,
      answer: entry.answer,
      ...(correctOption === undefined ? {} : { correct_option: correctOption }),
      explanation: entry.explanation,
      lesson_slug: "hash-tables",
    });
  }),

  http.get(`${BASE}/design-prompts`, () => {
    const { slug, title, difficulty, categories, status } = fx.designPrompt;
    return HttpResponse.json<Schemas["DesignSummary"][]>([
      { slug, title, difficulty, categories, status },
    ]);
  }),
  http.get(`${BASE}/design-prompts/:slug`, ({ params }) =>
    params["slug"] === fx.designPrompt.slug
      ? HttpResponse.json<Schemas["DesignPrompt"]>({
          ...fx.designPrompt,
          status: state.reviewed ? "reviewed" : state.attempt ? "in_progress" : "not_started",
          attempt: state.attempt,
        })
      : notFound(),
  ),
  http.put(`${BASE}/design-prompts/:slug/attempt`, async ({ request }) => {
    state.attempt = (await request.json()) as Schemas["DesignAttempt"];
    return noContent();
  }),
  http.get(`${BASE}/design-prompts/:slug/review`, () =>
    state.reviewed
      ? HttpResponse.json(review())
      : error(403, "review_locked", "Finish the attempt first."),
  ),
  http.post(`${BASE}/design-prompts/:slug/review`, () => {
    state.reviewed = true;
    return HttpResponse.json(review());
  }),
  http.put(`${BASE}/design-prompts/:slug/review/marks`, async ({ request }) => {
    state.marks = (await request.json()) as Schemas["RubricMarks"];
    return noContent();
  }),
  http.post(`${BASE}/design-prompts/:slug/review/feedback`, () =>
    eventStream(
      "Your notes cover the average rate. They don't mention the peak. What happens at the start of each hour?",
      () => 1,
    ),
  ),

  http.get(`${BASE}/home`, () => HttpResponse.json(fx.home)),
  http.get(`${BASE}/progress`, () => HttpResponse.json(fx.progress)),
];
