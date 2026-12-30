import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useEffect, useRef, useState, type ReactNode } from "react";

import { api, type Schemas } from "../../api/client";
import { Button } from "../../design/Button";
import { ConfirmDialog } from "../../design/Dialog";
import { WarningIcon } from "../../design/icons";
import { EmptyState } from "../../design/States";
import { announce } from "../../design/toast";
import { useResize } from "../../design/useResize";
import { UnreachableError } from "../../shell/api";
import { QueryView } from "../../shell/QueryView";
import { useTutorSlot, type TutorPage } from "../../shell/tutor";
import { Composer } from "./Composer";
import { pageKey, updateDraft } from "./drafts";
import { usePageHint } from "./hints";
import { Messages } from "./Messages";
import { statusQuery, useChat } from "./useChat";

const WARM_DELAY_MS = 300;
/** A longer reply is announced without its text, because a screen reader can't skip inside an announcement. */
const MAX_ANNOUNCED = 600;

const settingsLink = (
  <Link to="/settings" className="link">
    Open Settings
  </Link>
);

interface StatusText {
  title: string;
  detail?: string;
  action?: "settings" | "check";
}

function describe(status: Schemas["TutorStatus"] | undefined, error: Error | null): StatusText {
  if (error)
    return error instanceof UnreachableError
      ? {
          title: "The tutor is offline",
          detail: "The backend isn't running. You can write your question now and send it later.",
        }
      : { title: "Can't check the tutor", detail: error.message, action: "check" };
  if (!status) return { title: "Checking the tutor" };
  const name = status.model_name ?? "The model";
  switch (status.state) {
    case "ready":
      return { title: `${name} is ready` };
    case "loading":
      return {
        title: `${name} is loading`,
        detail: "You can already send a question. The reply starts when the model is ready.",
      };
    case "unloaded":
      return {
        title: `${name} isn't loaded`,
        detail: "Send a question to load it. The first reply takes longer.",
      };
    case "unavailable":
      return {
        title: "The tutor isn't available",
        detail: "Check in Settings that a model is downloaded. Saved messages stay here.",
        action: "check",
      };
    case "off":
      return {
        title: "The tutor is turned off",
        detail: "Turn it on in Settings to ask questions. Saved messages stay here.",
        action: "settings",
      };
  }
}

function StatusBar({ children }: { children: ReactNode }) {
  const status = useQuery(statusQuery);
  const { title, detail, action } = describe(status.data, status.error);
  const problem =
    status.error !== null || status.data?.state === "unavailable" || status.data?.state === "off";
  return (
    <div className="flex shrink-0 items-start gap-2 border-b border-border py-1 pr-1 pl-4">
      <div className="flex min-w-0 flex-1 flex-col items-start gap-1 py-1.5">
        <p className="flex items-start gap-2">
          {problem && <WarningIcon className="mt-0.5 size-4 shrink-0 text-warning" />}
          <span className={detail ? "font-semibold" : "text-text-secondary"}>{title}</span>
        </p>
        {detail && <p className="text-sm text-text-secondary">{detail}</p>}
        {action && (
          <div className="flex items-center gap-3 pt-1">
            {settingsLink}
            {action === "check" && (
              <Button
                pending={status.isFetching}
                onClick={() => {
                  void status.refetch();
                }}
              >
                Check again
              </Button>
            )}
          </div>
        )}
      </div>
      {children}
    </div>
  );
}

/** Loads the page into the model when the user opens the panel or changes page, so that the first reply is faster. */
function useWarm({ page_type, page_id }: TutorPage, ready: boolean) {
  const client = useQueryClient();
  useEffect(() => {
    if (!ready) return;
    // The panel can also be open because it was open last time. A page load alone must not start the model.
    if ("userActivation" in navigator && !navigator.userActivation.hasBeenActive) return;
    // The backend warms one page at a time, so skip pages that the user only passes through.
    const timer = setTimeout(() => {
      api.POST("/tutor/warm", { body: { page_type, page_id } }).then(
        () => client.invalidateQueries({ queryKey: statusQuery.queryKey }),
        () => undefined, // Only an optimization.
      );
    }, WARM_DELAY_MS);
    return () => {
      clearTimeout(timer);
    };
  }, [client, page_type, page_id, ready]);
}

function Conversation({ page }: { page: TutorPage }) {
  const key = pageKey(page);
  const scroller = useRef<HTMLDivElement>(null);
  const following = useRef(true);
  const lastTop = useRef(0);
  const [confirming, setConfirming] = useState(false);
  const status = useQuery(statusQuery);
  const hint = usePageHint(page);
  const chat = useChat(page, {
    onReply: () => {
      const text = [...(scroller.current?.querySelectorAll("[data-reply]") ?? [])].at(
        -1,
      )?.textContent;
      announce(
        text && text.length <= MAX_ANNOUNCED
          ? `The tutor replied: ${text}`
          : "The tutor finished a long reply. It is at the end of the conversation.",
      );
    },
  });
  useWarm(page, chat.saved.isSuccess);

  const toEnd = () => {
    if (following.current && scroller.current)
      scroller.current.scrollTop = scroller.current.scrollHeight;
  };
  useResize(scroller, toEnd);

  const state = status.data?.state;
  const enabled =
    chat.saved.isSuccess && !status.isError && state !== "off" && state !== "unavailable";
  const focusBox = () => {
    updateDraft(key, { focus: true });
  };
  const follow = () => {
    following.current = true;
    toEnd();
  };

  return (
    <div className="flex h-full flex-col">
      <StatusBar>
        <Button
          variant="quiet"
          disabled={chat.busy || (!chat.saved.data?.length && !chat.turn)}
          onClick={() => {
            setConfirming(true);
          }}
        >
          Clear
        </Button>
      </StatusBar>
      <div
        ref={scroller}
        role="region"
        aria-label="Messages"
        tabIndex={0}
        className="min-h-24 flex-1 overflow-auto px-4 py-3 -outline-offset-2"
        onScroll={({ currentTarget: { scrollTop, scrollHeight, clientHeight } }) => {
          // Any move up stops following, even a small one, so that new text never pulls the user back.
          if (scrollHeight - scrollTop - clientHeight <= 1) following.current = true;
          else if (scrollTop < lastTop.current) following.current = false;
          lastTop.current = scrollTop;
        }}
      >
        <div>
          <p className="mb-4 text-sm text-text-secondary">{hint.scope}</p>
          <QueryView
            query={chat.saved}
            loading="Loading the conversation"
            error="Can't load the conversation"
          >
            {(messages) => (
              <>
                {messages.length === 0 && !chat.turn && (
                  <EmptyState title="No messages on this page yet">{hint.start}</EmptyState>
                )}
                <Messages
                  messages={messages}
                  turn={chat.turn}
                  // The status already says this.
                  notice={state === "off" ? undefined : chat.notice}
                  loadingModel={state === "loading" || state === "unloaded"}
                  onRetry={
                    enabled && !chat.busy && (messages.length > 0 || chat.turn)
                      ? () => {
                          chat.retry();
                          follow();
                          focusBox();
                        }
                      : undefined
                  }
                />
              </>
            )}
          </QueryView>
        </div>
      </div>
      {state !== "off" && (
        <Composer
          draftKey={key}
          busy={chat.busy}
          enabled={enabled}
          onSend={(text, selection) => {
            const sent = chat.send(text, selection);
            if (sent) follow();
            return sent;
          }}
          onStop={chat.stop}
        />
      )}
      <ConfirmDialog
        open={confirming}
        onOpenChange={setConfirming}
        title="Delete this conversation?"
        description="This deletes the messages of this page. Other pages keep theirs. You can't undo this."
        confirmLabel="Delete conversation"
        danger
        onConfirm={() => {
          void chat.clear().then(focusBox);
        }}
      />
    </div>
  );
}

/** The body of the tutor panel. A new page gets a new instance, so a late reply can't reach another conversation. */
export default function Tutor() {
  const { page } = useTutorSlot();
  return <Conversation key={pageKey(page)} page={page} />;
}
