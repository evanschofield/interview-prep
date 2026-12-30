import { delay, http, HttpResponse } from "msw";

import lessonSource from "../../../content/lessons/data-structures/hash-tables.md?raw";
import type { Schemas } from "../api/client";
import * as fx from "./fixtures";

const BASE = "*/api/v1";

const initial = () => ({
  settings: fx.settings,
  revealed: false,
  hintLevel: 0,
  messages: [...fx.conversation],
  submissions: [...fx.submissions],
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

/** Put one of these words in the code, for example in a comment, to get that failure. */
function runResult(code: string): Schemas["RunResult"] {
  for (const [name, result] of Object.entries(fx.failures)) {
    if (code.includes(`mock:${name}`)) return result;
  }
  return fx.passed;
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

  http.get(`${BASE}/problems`, () => HttpResponse.json(fx.problems)),
  http.get(`${BASE}/problems/:slug`, ({ params }) => {
    const summary = fx.problems.find((p) => p.slug === params["slug"]);
    return summary
      ? HttpResponse.json<Schemas["Problem"]>({
          ...fx.problem,
          ...summary,
          hint_level: state.hintLevel,
        })
      : notFound();
  }),
  http.put(`${BASE}/problems/:slug/drafts/:language`, noContent),
  http.delete(`${BASE}/problems/:slug/drafts/:language`, noContent),
  http.post(`${BASE}/problems/:slug/run`, async ({ request }) => {
    const body = (await request.json()) as Schemas["RunRequest"];
    return HttpResponse.json(runResult(body.code));
  }),
  http.get(`${BASE}/problems/:slug/submissions`, () => HttpResponse.json(state.submissions)),
  http.post(`${BASE}/problems/:slug/submissions`, async ({ request }) => {
    const { code, language } = (await request.json()) as Schemas["CodeRequest"];
    const result = runResult(code);
    const submission: Schemas["Submission"] = {
      id: state.submissions.length + 1,
      language,
      code,
      verdict: result.verdict,
      passed_count: result.passed_count,
      total_count: result.total_count,
      created_at: Date.now(),
    };
    state.submissions.unshift(submission);
    return HttpResponse.json({ submission, result });
  }),
  http.get(`${BASE}/problems/:slug/solutions`, () =>
    state.revealed
      ? HttpResponse.json(fx.solutions)
      : error(403, "solutions_locked", "Confirm that you want to view the solutions first."),
  ),
  http.post(`${BASE}/problems/:slug/solutions/reveal`, () => {
    state.revealed = true;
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

  http.post(`${BASE}/problems/:slug/help`, async ({ request }) => {
    const body = (await request.json()) as { more_help: boolean };
    state.hintLevel = Math.min(5, Math.max(1, state.hintLevel + (body.more_help ? 1 : 0)));
    const quote = "If no plate appears twice, return `-1`.";
    const start = fx.problem.statement.indexOf(quote);
    return HttpResponse.json<Schemas["HelpResponse"]>({
      source: "model",
      message: fx.hints[state.hintLevel - 1] ?? fx.hints[0],
      question: "What should your code return when every plate is different?",
      hint_level: state.hintLevel,
      max_level: 5,
      highlights: [
        {
          target: "problem",
          start,
          end: start + quote.length,
          quote,
          category: "clue",
          note: "This case needs its own result.",
        },
      ],
    });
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
