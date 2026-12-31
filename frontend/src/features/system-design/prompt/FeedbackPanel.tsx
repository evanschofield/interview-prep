import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";

import { Button } from "../../../design/Button";
import { ErrorIcon } from "../../../design/icons";
import { Markdown } from "../../../design/Markdown";
import { formatDateTime } from "../../../shell/format";
import { Waiting } from "../../coding/problem/Waiting";
import { statusQuery } from "../../tutor/useChat";
import type { useFeedback } from "./useFeedback";

/** What a model on this computer says about the notes. It never has a score. */
export function FeedbackPanel({
  feedback: { feedback, earlier, busy, start, stop },
  hasNotes,
}: {
  feedback: ReturnType<typeof useFeedback>;
  hasNotes: boolean;
}) {
  const status = useQuery(statusQuery).data;
  const off = status?.state === "off" || status?.state === "unavailable";
  const text = feedback ? feedback.text : earlier?.content;
  return (
    <div className="flex max-w-prose flex-col items-start gap-3 px-4 py-3">
      <h2 className="text-lg font-semibold">AI feedback</h2>
      <p className="text-text-secondary">
        {status?.model_name ?? "The AI model"} runs on this computer, reads your notes and compares
        them with the rubric. It can&apos;t see the canvas, and it can be wrong. Your own marks
        count more.
      </p>
      {off ? (
        <p>
          {status.state === "off"
            ? "The AI tutor is turned off. "
            : "The AI model isn't available. "}
          <Link to="/settings" className="link">
            Open Settings
          </Link>
        </p>
      ) : (
        <div className="flex items-center gap-2">
          {busy ? (
            <Button onClick={stop}>Stop</Button>
          ) : (
            <Button onClick={start} disabled={!hasNotes}>
              {text ? "Ask again" : "Get AI feedback"}
            </Button>
          )}
          {!hasNotes && <p className="text-text-secondary">This attempt has no notes to read.</p>}
        </div>
      )}
      {feedback?.phase === "waiting" && (
        <Waiting
          label={
            feedback.position
              ? `Waiting in the queue, position ${String(feedback.position)}`
              : "Reading your notes"
          }
          slow="The first answer takes longer, because the model has to load."
        />
      )}
      {!feedback && earlier && (
        <p className="text-sm text-text-secondary">
          Feedback from {formatDateTime(earlier.created_at)}. It may be about an earlier attempt.
        </p>
      )}
      {text && (
        <div className="w-full border-l-2 border-control pl-4">
          <Markdown minHeadingLevel={3}>{text}</Markdown>
        </div>
      )}
      {feedback?.phase === "stopped" && (
        <p className="text-text-secondary">You stopped this feedback before it was finished.</p>
      )}
      {feedback?.phase === "failed" && (
        <p role="alert" className="flex items-start gap-2">
          <ErrorIcon className="mt-0.5 size-4 text-error" />
          {feedback.error}
        </p>
      )}
    </div>
  );
}
