import { useEffect, useState } from "react";

/** Milliseconds that each step stays on screen. */
export const SPEEDS = { slow: 4000, normal: 2200, fast: 900 } as const;

export type Speed = keyof typeof SPEEDS;

/** The position in a list of steps, and a clock that moves it. It never starts by itself. */
export function usePlayback(count: number, speed: Speed) {
  const [index, setIndex] = useState(0);
  const [playing, setPlaying] = useState(false);
  const last = count - 1;

  useEffect(() => {
    if (!playing) return;
    const timer = setTimeout(() => {
      setIndex(Math.min(index + 1, last));
      if (index + 1 >= last) setPlaying(false);
    }, SPEEDS[speed]);
    return () => {
      clearTimeout(timer);
    };
  }, [playing, index, last, speed]);

  return {
    index,
    playing,
    atStart: index === 0,
    atEnd: index === last,
    /** Moves to a step and stops the clock, because the user has taken over. */
    goTo: (target: number) => {
      setPlaying(false);
      setIndex(Math.min(Math.max(target, 0), last));
    },
    /** Starts or pauses. At the end it starts over. */
    toggle: () => {
      if (!playing && index === last) setIndex(0);
      setPlaying(!playing);
    },
  };
}
