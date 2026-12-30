import { useEffect, useState } from "react";

import { Button } from "../../../design/Button";
import { Menu } from "../../../design/Menu";

/** Formats seconds as `4:05` or `1:04:05`. */
export function formatDuration(seconds: number): string {
  const parts = [Math.floor(seconds / 3600), Math.floor(seconds / 60) % 60, seconds % 60];
  return (parts[0] ? parts : parts.slice(1))
    .map((part, index) => (index ? String(part).padStart(2, "0") : String(part)))
    .join(":");
}

/** Counts up from when the problem was opened. Its menu pauses and restarts it. */
export function Timer() {
  // `since` is when the clock last started, and `before` is what it had counted until then.
  const [clock, setClock] = useState<{ since: number | undefined; before: number }>(() => ({
    since: Date.now(),
    before: 0,
  }));
  const [now, setNow] = useState(() => Date.now());
  const running = clock.since !== undefined;
  useEffect(() => {
    if (!running) return;
    const interval = setInterval(() => {
      setNow(Date.now());
    }, 1000);
    return () => {
      clearInterval(interval);
    };
  }, [running]);

  const elapsed = clock.before + (clock.since === undefined ? 0 : Math.max(0, now - clock.since));
  const time = formatDuration(Math.floor(elapsed / 1000));
  return (
    <Menu
      trigger={
        <Button variant="quiet" aria-label={`Timer, ${time}${running ? "" : ", paused"}`}>
          <span className="tabular-nums">{time}</span>
          {!running && "paused"}
        </Button>
      }
      items={[
        {
          id: "toggle",
          label: running ? "Pause timer" : "Resume timer",
          onSelect: () => {
            const time = Date.now();
            setNow(time);
            setClock({ since: running ? undefined : time, before: elapsed });
          },
        },
        {
          id: "restart",
          label: "Restart timer",
          onSelect: () => {
            const time = Date.now();
            setNow(time);
            setClock({ since: time, before: 0 });
          },
        },
      ]}
    />
  );
}
