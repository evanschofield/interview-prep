import { delay, http, HttpResponse } from "msw";

import lessonSource from "../../../content/lessons/data-structures/hash-tables.md?raw";
import type { Schemas } from "../api/client";
import { emptyCodingState, helpFor, problemFor, runFor, submitFor } from "./coding";
import * as fx from "./fixtures";

const BASE = "*/api/v1";

const initial = () => ({
  settings: fx.settings,
  coding: emptyCodingState(),
  messages: [...fx.conversation],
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

function eventStream(text: string, messageId: number) {
  const encoder = new TextEncoder();
  const send = (event: string, data: unknown) =>
    encoder.encode(`event: ${event}\ndata: ${JSON.stringify(data)}\n\n`);
  const stream = new ReadableStream<Uint8Array>({
    async start(controller) {
      for (const word of text.split(/(?<= )/)) {
        controller.enqueue(send("delta", { text: word }));
        await delay(import.meta.env.MODE === "mock" ? 40 : 0);
      }
      controller.enqueue(send("done", { message_id: messageId }));
      controller.close();
    },
  });
  return new HttpResponse(stream, { headers: { "Content-Type": "text/event-stream" } });
}

const review = (): Schemas["DesignReview"] => ({
  ...fx.designReview,
  notes: state.attempt?.notes ?? fx.emptyStages,
  marks: state.marks,
});

/** One handler for every operation in api/openapi.yaml. */
export const handlers = [
  http.get(`${BASE}/health`, () => HttpResponse.json(fx.health)),
  http.get(`${BASE}/settings`, () => HttpResponse.json(state.settings)),
  http.put(`${BASE}/settings`, async ({ request }) => {
    state.settings = (await request.json()) as Schemas["Settings"];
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
    HttpResponse.json<Schemas["TutorStatus"]>({
      state: "ready",
      model_name: "Gemma 4 12B",
      queue_length: 0,
    }),
  ),
  http.post(`${BASE}/tutor/warm`, () => new HttpResponse(null, { status: 202 })),
  http.post(`${BASE}/tutor/chat`, async ({ request }) => {
    const { message } = (await request.json()) as Schemas["ChatRequest"];
    const reply =
      "Start with the smallest input. What does your code do when there is **one** plate?";
    const id = state.messages.length + 2;
    state.messages.push(
      { id: id - 1, role: "user", content: message, created_at: Date.now() },
      { id, role: "assistant", content: reply, created_at: Date.now() },
    );
    return eventStream(reply, id);
  }),
  http.get(`${BASE}/tutor/conversations/:page_type/:page_id`, () =>
    HttpResponse.json(state.messages),
  ),
  http.delete(`${BASE}/tutor/conversations/:page_type/:page_id`, () => {
    state.messages = [];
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
      1,
    ),
  ),

  http.get(`${BASE}/home`, () => HttpResponse.json(fx.home)),
  http.get(`${BASE}/progress`, () => HttpResponse.json(fx.progress)),
];
