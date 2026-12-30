import { queryOptions, useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";
import { flushSync } from "react-dom";

import { api, type Schemas } from "../../api/client";
import { announce, toast } from "../../design/toast";
import { ApiError, unwrap, UnreachableError } from "../../shell/api";
import type { TutorPage } from "../../shell/tutor";
import { getDraft, pageKey, updateDraft } from "./drafts";
import { readTutorEvents } from "./events";

type Message = Schemas["ChatMessage"];

/** New text is drawn at most this often, so a fast stream doesn't parse the whole reply for every word. */
const DRAW_INTERVAL_MS = 60;
const DROPPED = "The connection closed before the reply was finished.";

/** A question that is being answered, or whose answer didn't finish. */
export interface Turn {
  /** Identifies the turn on screen. */
  id: number;
  /** Saved messages up to this ID come before the turn. Later ones belong to it and stay hidden. */
  afterId: number;
  /** Undefined once the backend has saved the question, because it is then one of the saved messages. */
  question?: string | undefined;
  selection?: string | undefined;
  phase: "waiting" | "streaming" | "done" | "stopped" | "failed";
  /** Place in the queue. */
  position?: number | undefined;
  text: string;
  /** A safeguard replaced the text. */
  withdrawn: boolean;
  error?: string;
}

interface Run {
  controller: AbortController;
  turn: Turn;
  /** Everything received so far. The turn has what is drawn. */
  text: string;
  withdrawn: boolean;
  /** Replies that a retry is about to replace. They come back if it doesn't finish. */
  oldReplies: number[];
  timer?: ReturnType<typeof setTimeout> | undefined;
  /** Set when the run ended early. Resolves when the saved conversation is up to date again. */
  settling?: Promise<void>;
}

// The contract doesn't store these with a message, so they last until a reload.
const selections = new Map<number, string>();
const withdrawnReplies = new Set<number>();
// A saved message takes over the element of its turn, so finishing doesn't redraw it or lose selected text in it.
const elementKeys = new Map<number, string>();
let turns = 0;

/** The key of a turn's question or reply in the list. */
export const turnKey = (turn: number, part: "question" | "reply") => `${part}-${String(turn)}`;
/** The key of a saved message in the list. */
export const messageKey = (id: number) => elementKeys.get(id) ?? `message-${String(id)}`;

/** The lesson text that a saved question was about, if it was asked since the last reload. */
export const selectionOf = (id: number) => selections.get(id);
/** Whether a safeguard replaced a saved reply, if that happened since the last reload. */
export const wasWithdrawn = (id: number) => withdrawnReplies.has(id);

const newTurn = () => ({ id: ++turns, phase: "waiting", text: "", withdrawn: false }) as const;

class ReplyError extends Error {}

function conversationQuery({ page_type, page_id }: Schemas["PageRef"]) {
  return queryOptions({
    queryKey: ["conversation", page_type, page_id],
    queryFn: ({ signal }) =>
      unwrap(
        api.GET("/tutor/conversations/{page_type}/{page_id}", {
          params: { path: { page_type, page_id } },
          signal,
        }),
      ),
  });
}

/** Whether the model can answer. Polled quickly only while something is about to change. */
export const statusQuery = queryOptions({
  queryKey: ["tutor-status"],
  queryFn: ({ signal }) => unwrap(api.GET("/tutor/status", { signal })),
  refetchInterval: ({ state }) => {
    // The shell checks the connection and refreshes every query when it is back.
    if (state.status === "error") return false;
    return state.data?.state === "loading" ? 2_000 : 15_000;
  },
});

/** The saved conversation of one page and the reply in progress. Mount it once per page, with the page as its key. */
export function useChat(page: TutorPage, { onReply }: { onReply: () => void }) {
  const client = useQueryClient();
  const conversation = conversationQuery(page);
  const saved = useQuery(conversation);
  const [turn, setTurn] = useState<Turn>();
  const [notice, setNotice] = useState<string>();
  const latest = useRef<Run>(undefined);
  const key = pageKey(page);

  const isBusy = (run: Run | undefined) =>
    run !== undefined && ["waiting", "streaming", "done"].includes(run.turn.phase);
  const update = (run: Run, change: Partial<Turn>) => {
    run.turn = { ...run.turn, ...change };
    if (latest.current === run) setTurn(run.turn);
  };
  const draw = (run: Run) => {
    clearTimeout(run.timer);
    run.timer = undefined;
    const { text, withdrawn } = run;
    update(run, { phase: "streaming", position: undefined, text, withdrawn });
  };
  const finish = (run: Run, message?: string) => {
    if (latest.current !== run) return;
    latest.current = undefined;
    setTurn(undefined);
    setNotice(message);
  };
  const refresh = async (): Promise<Message[]> => {
    // A request that is already running may have started before the last change.
    await client.cancelQueries({ queryKey: conversation.queryKey });
    return client.query({ ...conversation, staleTime: 0 });
  };

  const refreshStatus = () => {
    void client.invalidateQueries({ queryKey: statusQuery.queryKey });
  };

  /** Compares an ended turn with what the backend saved. */
  const settle = async (run: Run) => {
    let messages;
    try {
      messages = await refresh();
    } catch {
      return; // The turn stays on screen, and Retry looks again.
    }
    const { afterId, question, selection, withdrawn, phase, error } = run.turn;
    const later = messages.filter((message) => message.id > afterId);
    const savedQuestion =
      question === undefined
        ? undefined
        : later.find(({ role, content }) => role === "user" && content === question);
    if (savedQuestion) {
      elementKeys.set(savedQuestion.id, turnKey(run.turn.id, "question"));
      if (selection) selections.set(savedQuestion.id, selection);
    }
    const replies = later.filter(({ role }) => role === "assistant");
    const reply = replies.findLast(({ id }) => !run.oldReplies.includes(id));
    if (reply) {
      elementKeys.set(reply.id, turnKey(run.turn.id, "reply"));
      if (withdrawn) withdrawnReplies.add(reply.id);
      finish(run);
    } else if (replies.length > 0) {
      finish(run, `${phase === "stopped" ? "Stopped." : (error ?? "")} The earlier reply is kept.`);
    } else if (savedQuestion) {
      update(run, { afterId: savedQuestion.id, question: undefined });
    }
  };

  /** Finds out what a retry must send. Only the backend knows whether it saved the question. */
  const prepareRetry = async (run: Run): Promise<boolean> => {
    const messages = await refresh();
    const { afterId, question, selection } = run.turn;
    const last = messages.findLast(({ role }) => role === "user");
    if (question !== undefined && (!last || last.id <= afterId || last.content !== question)) {
      update(run, { afterId: messages.at(-1)?.id ?? 0 });
      return false;
    }
    if (!last) throw new ReplyError("There is no question to answer again.");
    run.oldReplies = messages.filter(({ id }) => id > last.id).map(({ id }) => id);
    update(run, {
      afterId: last.id,
      question: undefined,
      selection: selections.get(last.id) ?? selection,
    });
    return true;
  };

  const stream = async (run: Run, retry: boolean) => {
    const { signal } = run.controller;
    const isRetry = retry && (await prepareRetry(run));
    if (signal.aborted) return;
    const { question, afterId, selection } = run.turn;
    const message =
      question ??
      client.getQueryData(conversation.queryKey)?.find(({ id }) => id === afterId)?.content ??
      "";
    const code = page.getCode?.();
    const body = await unwrap(
      api.POST("/tutor/chat", {
        body: {
          page: { page_type: page.page_type, page_id: page.page_id },
          message,
          ...(code ? { code: code.code, language: code.language } : {}),
          ...(selection ? { selection } : {}),
          retry: isRetry,
        },
        signal,
        parseAs: "stream",
      }),
    );
    if (!body) throw new ReplyError(DROPPED);
    refreshStatus(); // A question can start loading the model.

    for await (const event of readTutorEvents(body)) {
      if (run.controller.signal.aborted) return;
      switch (event.type) {
        case "queued":
          update(run, { position: event.position });
          announce(`Waiting in the queue, position ${String(event.position)}.`);
          break;
        case "delta":
          run.text += event.text;
          run.timer ??= setTimeout(() => {
            draw(run);
          }, DRAW_INTERVAL_MS);
          break;
        case "replace":
          // Drawn at once, because the old text must not stay on screen.
          run.text = event.text;
          run.withdrawn = true;
          draw(run);
          announce("The tutor withdrew its reply and is replacing it.");
          break;
        case "error":
          throw new ReplyError(event.error.message);
        case "done":
          flushSync(() => {
            draw(run);
            update(run, { phase: "done" });
          });
          onReply();
          await settle(run);
          return;
      }
    }
    throw new ReplyError(DROPPED);
  };

  const start = async (initial: Turn, retry: boolean) => {
    const previous = latest.current;
    const run: Run = {
      controller: new AbortController(),
      turn: initial,
      text: "",
      withdrawn: false,
      oldReplies: [],
    };
    latest.current = run;
    setTurn(initial);
    setNotice(undefined);
    const { signal } = run.controller;
    try {
      if (previous?.settling) {
        await previous.settling;
        if (!retry)
          update(run, { afterId: client.getQueryData(conversation.queryKey)?.at(-1)?.id ?? 0 });
      }
      await stream(run, retry);
      // Still set if the conversation couldn't be read again. That must not block the next question.
      if (latest.current === run) latest.current = undefined;
    } catch (error) {
      if (signal.aborted) return;
      const { question, selection } = run.turn;
      const known =
        error instanceof ReplyError ||
        error instanceof ApiError ||
        error instanceof UnreachableError;
      const message = known ? error.message : DROPPED;
      announce(message, "assertive");
      if (error instanceof ApiError && (question === undefined || getDraft(key).text === "")) {
        // The backend refused before it saved anything, so an unsaved question goes back to the message box.
        if (question !== undefined) updateDraft(key, { text: question, selection });
        finish(run, message);
        return;
      }
      if (run.timer) draw(run);
      update(run, { phase: "failed", position: undefined, error: message });
      run.settling = settle(run);
    } finally {
      refreshStatus();
    }
  };

  const stop = () => {
    const run = latest.current;
    if (!run || !isBusy(run) || run.turn.phase === "done") return;
    run.controller.abort();
    if (run.timer) draw(run);
    update(run, { phase: "stopped", position: undefined });
    announce("Stopped.");
    run.settling = settle(run);
  };

  const { page_type, page_id } = page;
  useEffect(
    () => () => {
      const run = latest.current;
      latest.current = undefined;
      if (!run) return;
      run.controller.abort();
      clearTimeout(run.timer);
      // The backend may have saved the question, so the page must read its conversation again when it is back.
      void client.invalidateQueries({ queryKey: ["conversation", page_type, page_id] });
    },
    [client, page_type, page_id],
  );

  const clear = async () => {
    try {
      await unwrap(
        api.DELETE("/tutor/conversations/{page_type}/{page_id}", {
          params: { path: { page_type, page_id } },
        }),
      );
    } catch (error) {
      const reason = error instanceof Error ? error.message : "";
      toast(`The conversation wasn't deleted. ${reason}`, "error");
      return;
    }
    await client.cancelQueries({ queryKey: conversation.queryKey });
    client.setQueryData(conversation.queryKey, []);
    latest.current = undefined;
    setTurn(undefined);
    setNotice(undefined);
    announce("Conversation deleted.");
  };

  return {
    saved,
    turn,
    notice,
    busy: turn !== undefined && ["waiting", "streaming"].includes(turn.phase),
    /** Returns false when it can't send, because the last reply is still being saved. */
    send: (question: string, selection?: string): boolean => {
      if (isBusy(latest.current)) return false;
      const afterId = saved.data?.at(-1)?.id ?? 0;
      void start({ afterId, question, selection, ...newTurn() }, false);
      return true;
    },
    /** Asks the last question again. The new reply replaces the old one. */
    retry: () => {
      if (isBusy(latest.current)) return;
      const lastQuestion = saved.data?.findLast(({ role }) => role === "user")?.id ?? 0;
      const { afterId, question, selection } = turn ?? { afterId: lastQuestion };
      void start({ afterId, question, selection, ...newTurn() }, true);
    },
    stop,
    clear,
  };
}
