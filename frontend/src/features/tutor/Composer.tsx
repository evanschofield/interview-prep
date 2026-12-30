import { useEffect, useRef, type KeyboardEvent } from "react";

import { Button, IconButton } from "../../design/Button";
import { CloseIcon } from "../../design/icons";
import { TextArea } from "../../design/TextField";
import { announce } from "../../design/toast";
import { MAX_MESSAGE, MAX_SELECTION, updateDraft, useDraft } from "./drafts";

/** The counter appears for the last part of the limit only. */
const NEAR_LIMIT = MAX_MESSAGE - 400;
const count = (value: number) => value.toLocaleString("en-US");

function isComposing({ nativeEvent }: KeyboardEvent): boolean {
  // Safari ends the composition before the Enter that confirms it, and marks that key only with this code.
  // eslint-disable-next-line @typescript-eslint/no-deprecated
  return nativeEvent.isComposing || nativeEvent.keyCode === 229;
}

export interface ComposerProps {
  draftKey: string;
  busy: boolean;
  /** Whether the tutor can take a question at all. */
  enabled: boolean;
  /** Returns whether the message was accepted. */
  onSend: (text: string, selection?: string) => boolean;
  onStop: () => void;
}

/** The message box with Send and Stop, and the lesson text that the question is about. */
export function Composer({ draftKey, busy, enabled, onSend, onStop }: ComposerProps) {
  const { text, selection, focus } = useDraft(draftKey);
  const box = useRef<HTMLTextAreaElement>(null);
  const length = text.trim().length;
  const tooLong = length > MAX_MESSAGE;
  const canSend = enabled && !busy && length > 0 && !tooLong;
  const counter = `${count(length)} of ${count(MAX_MESSAGE)} characters`;

  useEffect(() => {
    if (!focus) return;
    box.current?.focus();
    updateDraft(draftKey, { focus: false });
  }, [focus, draftKey]);
  useEffect(() => {
    if (tooLong) announce("The message is too long to send.");
  }, [tooLong]);

  const send = () => {
    if (!canSend || !onSend(text.trim(), selection)) return;
    updateDraft(draftKey, { text: "", selection: undefined });
    box.current?.focus();
  };

  return (
    <form
      className="flex shrink-0 flex-col gap-2 border-t border-border px-4 py-3"
      onSubmit={(event) => {
        event.preventDefault();
        send();
      }}
    >
      {selection && (
        <div className="flex items-start gap-1 rounded-sm border border-border bg-background py-1 pr-1 pl-2">
          <div className="min-w-0 flex-1 py-1 text-sm">
            <p className="text-text-secondary">
              About this text
              {selection.length >= MAX_SELECTION - 1 &&
                ` (the first ${count(MAX_SELECTION)} characters)`}
            </p>
            <blockquote className="mt-0.5 line-clamp-3 wrap-anywhere">{selection}</blockquote>
          </div>
          <IconButton
            label="Remove the selected text"
            icon={<CloseIcon />}
            onClick={() => {
              updateDraft(draftKey, { selection: undefined });
              box.current?.focus();
            }}
          />
        </div>
      )}
      <TextArea
        ref={box}
        label="Message"
        hideLabel
        placeholder="Ask the tutor"
        rows={3}
        value={text}
        description={
          length >= NEAR_LIMIT && !tooLong ? counter : "Enter sends. Shift+Enter adds a line."
        }
        error={tooLong ? `${counter}. Shorten the message to send it.` : undefined}
        onChange={(event) => {
          updateDraft(draftKey, { text: event.target.value });
        }}
        onKeyDown={(event) => {
          if (event.key !== "Enter" || event.shiftKey || isComposing(event)) return;
          event.preventDefault();
          if (!event.repeat) send();
        }}
      />
      <div className="flex items-center gap-2">
        <p className="min-w-0 flex-1 text-sm text-text-secondary">
          The tutor can be wrong. Check what it says.
        </p>
        {busy && (
          <Button
            onClick={() => {
              onStop();
              box.current?.focus();
            }}
          >
            Stop
          </Button>
        )}
        <Button type="submit" disabled={!canSend}>
          Send
        </Button>
      </div>
    </form>
  );
}
