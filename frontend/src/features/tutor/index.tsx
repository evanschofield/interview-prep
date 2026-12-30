import { useQuery } from "@tanstack/react-query";

import { api, type Schemas } from "../../api/client";
import { Markdown } from "../../design/Markdown";
import { EmptyState } from "../../design/States";
import { unwrap } from "../../shell/api";
import { QueryView } from "../../shell/QueryView";
import { useTutorSlot } from "../../shell/tutor";

const STATES: Record<Schemas["TutorStatus"]["state"], string> = {
  ready: "Ready",
  loading: "Loading the model",
  unloaded: "The model loads with your first message",
  unavailable: "Unavailable",
  off: "Turned off in Settings",
};

/** The body of the tutor panel: the model's state and the saved conversation for this page. */
export default function Tutor() {
  const { page } = useTutorSlot();
  const { page_type, page_id } = page;
  const status = useQuery({
    queryKey: ["tutor-status"],
    queryFn: ({ signal }) => unwrap(api.GET("/tutor/status", { signal })),
  });
  const messages = useQuery({
    queryKey: ["conversation", page_type, page_id],
    queryFn: ({ signal }) =>
      unwrap(
        api.GET("/tutor/conversations/{page_type}/{page_id}", {
          params: { path: { page_type, page_id } },
          signal,
        }),
      ),
  });
  return (
    <div className="flex flex-col gap-3 px-4 py-3">
      {status.data && (
        <p className="text-text-secondary">
          {STATES[status.data.state]}
          {status.data.model_name && ` (${status.data.model_name})`}. The tutor can be wrong.
        </p>
      )}
      <QueryView
        query={messages}
        loading="Loading the conversation"
        error="Can't load the conversation"
      >
        {(all) =>
          all.length === 0 ? (
            <EmptyState title="This page has no saved conversation." />
          ) : (
            <ol aria-label="Conversation" className="flex flex-col gap-4">
              {all.map((message) => (
                <li key={message.id}>
                  <p className="text-sm text-text-secondary">
                    {message.role === "user" ? "You" : "Tutor"}
                  </p>
                  <Markdown minHeadingLevel={3}>{message.content}</Markdown>
                </li>
              ))}
            </ol>
          )
        }
      </QueryView>
    </div>
  );
}
