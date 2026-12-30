import { memo, type ReactNode } from "react";

import type { Schemas } from "../../api/client";
import { Button } from "../../design/Button";
import { ErrorIcon, WarningIcon } from "../../design/icons";
import { Markdown } from "../../design/Markdown";
import { messageKey, selectionOf, turnKey, wasWithdrawn, type Turn } from "./useChat";

function Note({ kind, children }: { kind?: "warning" | "error"; children: ReactNode }) {
  return (
    <p className="mt-2 flex items-start gap-2 text-sm text-text-secondary">
      {kind === "warning" && <WarningIcon className="mt-0.5 size-4 shrink-0 text-warning" />}
      {kind === "error" && <ErrorIcon className="mt-0.5 size-4 shrink-0 text-error" />}
      <span className="min-w-0 wrap-anywhere">{children}</span>
    </p>
  );
}

function Speaker({ children }: { children: string }) {
  return <p className="mb-1 text-sm font-semibold text-text-secondary">{children}</p>;
}

const Question = memo(function Question({
  text,
  selection,
}: {
  text: string;
  selection: string | undefined;
}) {
  return (
    <li className="border-t border-border pt-4 first:border-t-0 first:pt-0">
      <Speaker>You</Speaker>
      {selection && (
        <blockquote className="mb-2 line-clamp-3 border-l border-control pl-3 text-sm wrap-anywhere text-text-secondary">
          {selection}
        </blockquote>
      )}
      {/* Shown as typed. Only text from the tutor is Markdown. */}
      <p className="markdown-compact wrap-anywhere whitespace-pre-wrap">{text}</p>
    </li>
  );
});

const Reply = memo(function Reply({
  text,
  withdrawn,
  busy = false,
  children,
}: {
  text: string;
  withdrawn: boolean;
  busy?: boolean;
  children?: ReactNode;
}) {
  return (
    <li aria-busy={busy}>
      <Speaker>Tutor</Speaker>
      {withdrawn && (
        <div className="mb-2">
          <Note kind="warning">
            The first version of this reply was withdrawn because it broke a rule for this page,
            such as giving away an answer. This text replaces it.
          </Note>
        </div>
      )}
      {text && (
        <div data-reply>
          <Markdown minHeadingLevel={3}>{text}</Markdown>
        </div>
      )}
      {children}
    </li>
  );
});

function Progress({ turn, loadingModel }: { turn: Turn; loadingModel: boolean }) {
  switch (turn.phase) {
    case "waiting":
      if (turn.position !== undefined)
        return <Note>Waiting in the queue, position {turn.position}.</Note>;
      return (
        <Note>
          {loadingModel ? "Loading the model. The reply comes after that." : "Working on it"}
        </Note>
      );
    case "stopped":
      return (
        <Note>
          {turn.text ? "Stopped. This part of the reply isn't saved." : "Stopped before the reply."}
        </Note>
      );
    case "failed":
      return (
        <Note kind="error">
          {turn.error} {turn.text && "This part of the reply isn't saved."}
        </Note>
      );
    default:
      return null;
  }
}

export interface MessagesProps {
  messages: Schemas["ChatMessage"][];
  turn: Turn | undefined;
  notice: string | undefined;
  loadingModel: boolean;
  /** Undefined while a retry isn't possible. */
  onRetry: (() => void) | undefined;
}

/** The saved messages, the turn in progress and the way to try again. */
export function Messages({ messages, turn, notice, loadingModel, onRetry }: MessagesProps) {
  const shown = turn ? messages.filter(({ id }) => id <= turn.afterId) : messages;
  const unanswered = !turn && messages.at(-1)?.role === "user";
  return (
    <>
      {(shown.length > 0 || turn) && (
        <ol aria-label="Conversation" className="flex flex-col gap-4">
          {[
            ...shown.map(({ id, role, content }) =>
              role === "user" ? (
                <Question key={messageKey(id)} text={content} selection={selectionOf(id)} />
              ) : (
                <Reply key={messageKey(id)} text={content} withdrawn={wasWithdrawn(id)} />
              ),
            ),
            turn?.question !== undefined && (
              <Question
                key={turnKey(turn.id, "question")}
                text={turn.question}
                selection={turn.selection}
              />
            ),
            turn && (
              <Reply
                key={turnKey(turn.id, "reply")}
                text={turn.text}
                withdrawn={turn.withdrawn}
                busy={turn.phase === "waiting" || turn.phase === "streaming"}
              >
                <Progress turn={turn} loadingModel={loadingModel} />
              </Reply>
            ),
          ]}
        </ol>
      )}
      {unanswered && !notice && <Note>This question has no reply yet.</Note>}
      {notice && <Note kind="error">{notice}</Note>}
      {onRetry && (
        <div className="mt-3">
          <Button onClick={onRetry} tooltip="Get a new reply to your last question">
            Retry
          </Button>
        </div>
      )}
    </>
  );
}
