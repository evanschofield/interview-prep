import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { api } from "../../api/client";
import { announce } from "../../design/toast";
import { ApiError, unwrap } from "../../shell/api";
import {
  loadSession,
  newSession,
  storeSession,
  timeLeft,
  type Filters,
  type Reveal,
  type Session,
} from "./session";

/** Body of `/rapid-fire/items/{item_id}/answer`. */
export interface AnswerBody {
  option?: number;
  reason?: string;
  self_correct?: boolean;
}

/** Runs a session: serves questions, sends answers and keeps the results. */
export function useSession() {
  const client = useQueryClient();
  const [session, setSession] = useState(loadSession);
  const [busy, setBusy] = useState(false);
  const [failure, setFailure] = useState<{ error: Error; retry: () => void }>();
  // Two quick key presses arrive before the page is drawn again.
  const running = useRef(false);

  useEffect(() => {
    storeSession(session);
  }, [session]);

  const active = session !== undefined && session.ended === undefined;
  useEffect(() => {
    if (!active) return;
    let last = Date.now();
    const interval = setInterval(() => {
      const now = Date.now();
      // A laptop that slept shouldn't use up the session.
      const passed = Math.min(now - last, 2_000);
      last = now;
      setSession((old) => old && { ...old, elapsed: old.elapsed + passed });
    }, 1_000);
    return () => {
      clearInterval(interval);
    };
  }, [active]);

  const request = async (work: () => Promise<void>) => {
    if (running.current) return;
    running.current = true;
    setBusy(true);
    try {
      await work();
      setFailure(undefined);
    } catch (error) {
      setFailure({
        error: error instanceof Error ? error : new Error("Unknown error."),
        retry: () => void request(work),
      });
    } finally {
      running.current = false;
      setBusy(false);
    }
  };

  const serve = (from: Session) =>
    request(async () => {
      const { topics, difficulties, dueOnly } = from.filters;
      try {
        const item = await unwrap(
          api.POST("/rapid-fire/next", {
            body: {
              session_id: from.id,
              due_only: dueOnly,
              ...(topics.length > 0 ? { topics } : {}),
              ...(difficulties.length > 0 ? { difficulties } : {}),
            },
          }),
        );
        setSession((old) => old && { ...old, current: { item } });
      } catch (error) {
        if (!(error instanceof ApiError && error.code === "no_questions")) throw error;
        setSession((old) => old && { ...old, current: undefined, ended: "no_questions" });
        announce("There are no more questions.");
      }
    });

  const start = (filters: Filters) => {
    const next = newSession(filters);
    setFailure(undefined);
    setSession(next);
    void serve(next);
  };

  const answer = (body: AnswerBody) =>
    request(async () => {
      const item = session?.current?.item;
      if (!item) return;
      const reveal: Reveal = await unwrap(
        api.POST("/rapid-fire/items/{item_id}/answer", {
          params: { path: { item_id: item.item_id } },
          body,
        }),
      );
      const { correct } = reveal;
      setSession((old) => {
        if (old?.current?.item.item_id !== item.item_id) return old;
        const option = body.option ?? old.current.option;
        const others = old.answered.filter((entry) => entry.item.item_id !== item.item_id);
        return {
          ...old,
          current: { item, reveal, ...(option === undefined ? {} : { option }) },
          answered:
            typeof correct === "boolean"
              ? [
                  ...others,
                  { item, correct, answer: reveal.answer, lesson_slug: reveal.lesson_slug },
                ]
              : old.answered,
        };
      });
      announce(
        typeof correct !== "boolean"
          ? `Answer: ${reveal.answer}`
          : `${correct ? "Right." : "Not right."} ${reveal.explanation}`,
      );
      for (const queryKey of [["home"], ["rapid-fire-topics"]])
        void client.invalidateQueries({ queryKey });
    });

  return {
    session,
    busy,
    failure,
    start,
    answer: (body: AnswerBody) => void answer(body),
    /** Goes to the next question, or to the summary when the time is up. */
    next: () => {
      if (!session) return;
      if (timeLeft(session) === 0) setSession({ ...session, current: undefined, ended: "time" });
      else void serve(session);
    },
    stop: () => {
      setFailure(undefined);
      setSession((old) => old && { ...old, current: undefined, ended: "stopped" });
    },
    /** Goes back to the filters. */
    close: () => {
      setFailure(undefined);
      setSession(undefined);
    },
  };
}
