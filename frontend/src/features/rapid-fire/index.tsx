import { Button } from "../../design/Button";
import { ErrorState, LoadingState } from "../../design/States";
import { Page } from "../../shell/Page";
import { formatDuration } from "../coding/problem/Timer";
import { Question } from "./Question";
import { timeLeft } from "./session";
import { Setup } from "./Setup";
import { Summary } from "./Summary";
import { useSession } from "./useSession";

/** Short questions one after another: first the filters, then the session, then its summary. */
export default function RapidFire() {
  const { session, busy, failure, start, answer, next, stop, close } = useSession();
  if (!session)
    return (
      <Page title="Rapid fire">
        <Setup onStart={start} />
      </Page>
    );
  if (session.ended)
    return (
      <Page title="Rapid fire">
        <Summary
          session={session}
          onAgain={() => {
            start(session.filters);
          }}
          onClose={close}
        />
      </Page>
    );

  const { current, answered } = session;
  const left = timeLeft(session);
  const right = answered.filter(({ correct }) => correct).length;
  return (
    <Page
      title="Rapid fire"
      actions={
        <>
          {answered.length > 0 && (
            <p className="text-text-secondary tabular-nums">
              {right} of {answered.length} right
            </p>
          )}
          {left !== undefined && (
            <p className="min-w-12 text-right tabular-nums">
              <span className="sr-only">Time left: </span>
              {left > 0 ? formatDuration(Math.ceil(left / 1000)) : "Time is up"}
            </p>
          )}
          <Button variant="quiet" onClick={stop}>
            End session
          </Button>
        </>
      }
    >
      {current ? (
        <Question
          key={current.item.item_id}
          current={current}
          busy={busy}
          onAnswer={answer}
          onNext={next}
          last={left === 0}
        />
      ) : (
        busy && <LoadingState label="Loading a question" />
      )}
      {failure && (
        <ErrorState
          title={current ? "Can't send this" : "Can't load a question"}
          message={failure.error.message}
          onRetry={failure.retry}
          retrying={busy}
        />
      )}
      {!current && !busy && !failure && (
        // A reload in the middle of loading a question ends up here.
        <div>
          <Button variant="primary" onClick={next}>
            Next question
          </Button>
        </div>
      )}
    </Page>
  );
}
