import { useEffect, useState } from "react";

import { Button } from "../../design/Button";
import { Menu } from "../../design/Menu";
import { announce } from "../../design/toast";
import { formatDuration } from "../coding/problem/Timer";

/** The usual length of a system design interview. */
export const INTERVIEW_MS = 45 * 60_000;

/** `endsAt` while it runs, and `left` while it is paused. */
type Clock = { endsAt: number } | { left: number };

function read(key: string): Clock | undefined {
  try {
    const { endsAt, left } = JSON.parse(localStorage.getItem(key) ?? "null") as {
      endsAt?: unknown;
      left?: unknown;
    };
    if (typeof endsAt === "number") return { endsAt };
    if (typeof left === "number") return { left };
  } catch {
    // Nothing usable is stored.
  }
  return undefined;
}

/** An optional clock for one attempt. It goes on over a reload, and nothing is locked when the time is up. */
export function Countdown({ slug }: { slug: string }) {
  const key = `design-timer:${slug}`;
  const [clock, setClock] = useState(() => read(key));
  const [now, setNow] = useState(() => Date.now());
  const change = (next: Clock | undefined) => {
    if (next) localStorage.setItem(key, JSON.stringify(next));
    else localStorage.removeItem(key);
    setNow(Date.now());
    setClock(next);
  };

  const running = clock !== undefined && "endsAt" in clock;
  const left = clock ? Math.max(0, "endsAt" in clock ? clock.endsAt - now : clock.left) : 0;
  const ticking = running && left > 0;
  useEffect(() => {
    if (!ticking) return;
    const interval = setInterval(() => {
      const time = Date.now();
      setNow(time);
      if (time >= clock.endsAt) announce("Time is up. You can keep working.");
    }, 1000);
    return () => {
      clearInterval(interval);
    };
  }, [ticking, clock]);

  if (!clock)
    return (
      <Button
        variant="quiet"
        onClick={() => {
          change({ endsAt: Date.now() + INTERVIEW_MS });
          announce("The timer runs for 45 minutes.");
        }}
      >
        Start 45-minute timer
      </Button>
    );
  const time = formatDuration(Math.ceil(left / 1000));
  const state = left === 0 ? "Time is up" : running ? "" : "paused";
  return (
    <Menu
      trigger={
        <Button variant="quiet" aria-label={`Timer, ${state || `${time} left`}`}>
          {left > 0 && <span className="tabular-nums">{time}</span>}
          {state}
        </Button>
      }
      items={[
        ...(left > 0
          ? [
              {
                id: "toggle",
                label: running ? "Pause timer" : "Resume timer",
                onSelect: () => {
                  const time = Date.now();
                  change(
                    "endsAt" in clock
                      ? { left: Math.max(0, clock.endsAt - time) }
                      : { endsAt: time + clock.left },
                  );
                },
              },
            ]
          : []),
        {
          id: "restart",
          label: "Restart timer",
          onSelect: () => {
            change({ endsAt: Date.now() + INTERVIEW_MS });
          },
        },
        {
          id: "remove",
          label: "Remove timer",
          onSelect: () => {
            change(undefined);
          },
        },
      ]}
    />
  );
}
