import { useQuery, useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { api } from "../../../api/client";
import { announce } from "../../../design/toast";
import { ApiError, unwrap, UnreachableError } from "../../../shell/api";
import { readTutorEvents } from "../../tutor/events";

const DROPPED = "The connection closed before the feedback was finished.";
/** The backend saves feedback in the conversation of the prompt, as the reply to this message. */
const REQUEST = "Give me feedback on my notes.";

export interface Feedback {
  phase: "waiting" | "streaming" | "done" | "stopped" | "failed";
  text: string;
  position?: number | undefined;
  error?: string;
}

class FeedbackError extends Error {}

/** Asks the model for feedback on the notes, and finds the last feedback again after a reload. */
export function useFeedback(slug: string) {
  const client = useQueryClient();
  const [feedback, setFeedback] = useState<Feedback>();
  const running = useRef<AbortController>(undefined);

  const conversation = useQuery({
    queryKey: ["conversation", "design", slug],
    queryFn: ({ signal }) =>
      unwrap(
        api.GET("/tutor/conversations/{page_type}/{page_id}", {
          params: { path: { page_type: "design", page_id: slug } },
          signal,
        }),
      ),
  });
  const messages = conversation.data ?? [];
  const asked = messages.findLastIndex(
    ({ role, content }) => role === "user" && content === REQUEST,
  );
  const reply = asked === -1 ? undefined : messages[asked + 1];
  const earlier = reply?.role === "assistant" ? reply : undefined;

  useEffect(
    () => () => {
      running.current?.abort();
    },
    [],
  );

  const start = async () => {
    if (running.current) return;
    const controller = new AbortController();
    const { signal } = controller;
    running.current = controller;
    let text = "";
    setFeedback({ phase: "waiting", text });
    announce("Asking for feedback.");
    try {
      const body = await unwrap(
        api.POST("/design-prompts/{slug}/review/feedback", {
          params: { path: { slug } },
          signal,
          parseAs: "stream",
        }),
      );
      if (!body) throw new FeedbackError(DROPPED);
      let done = false;
      for await (const event of readTutorEvents(body)) {
        if (event.type === "queued")
          setFeedback({ phase: "waiting", text, position: event.position });
        if (event.type === "error") throw new FeedbackError(event.error.message);
        if (event.type === "delta" || event.type === "replace") {
          text = event.type === "delta" ? text + event.text : event.text;
          setFeedback({ phase: "streaming", text });
        }
        if (event.type === "done") {
          done = true;
          break;
        }
      }
      if (!done) throw new FeedbackError(DROPPED);
      setFeedback({ phase: "done", text });
      announce("The feedback is ready.");
    } catch (error) {
      if (signal.aborted) {
        setFeedback({ phase: "stopped", text });
        return;
      }
      const known =
        error instanceof FeedbackError ||
        error instanceof ApiError ||
        error instanceof UnreachableError;
      const message = known ? error.message : DROPPED;
      setFeedback({ phase: "failed", text, error: message });
      announce(message, "assertive");
    } finally {
      if (running.current === controller) running.current = undefined;
      void client.invalidateQueries({ queryKey: ["conversation", "design", slug] });
      void client.invalidateQueries({ queryKey: ["tutor-status"] });
    }
  };

  return {
    feedback,
    earlier,
    busy: feedback?.phase === "waiting" || feedback?.phase === "streaming",
    start: () => {
      void start();
    },
    stop: () => {
      running.current?.abort();
      announce("Stopped.");
    },
  };
}
