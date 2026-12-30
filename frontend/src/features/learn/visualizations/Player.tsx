import { useId, useMemo, useState, type KeyboardEvent } from "react";

import { Button } from "../../../design/Button";
import { Select } from "../../../design/Select";
import { FigureView, markLines, ToneSample } from "./Figures";
import type { Example, Tone, Visualization } from "./model";
import { usePlayback, type Speed } from "./usePlayback";

const SPEED_OPTIONS: { value: Speed; label: string }[] = [
  { value: "slow", label: "Slow" },
  { value: "normal", label: "Normal" },
  { value: "fast", label: "Fast" },
];

function Steps({ example, speed }: { example: Example; speed: Speed }) {
  const steps = useMemo(() => example.steps(), [example]);
  const marks = useMemo(
    () =>
      steps[0]?.figures.map((_, i) =>
        Math.max(...steps.map(({ figures }) => (figures[i] ? markLines(figures[i]) : 0))),
      ),
    [steps],
  );
  const playback = usePlayback(steps.length, speed);
  const { index, playing, atStart, atEnd, goTo, toggle } = playback;
  const step = steps[index];

  const onKeyDown = (event: KeyboardEvent) => {
    if (event.ctrlKey || event.metaKey || event.altKey || event.shiftKey) return;
    // The slider moves by itself.
    if (event.target instanceof HTMLInputElement) return;
    const target = {
      ArrowLeft: index - 1,
      ArrowRight: index + 1,
      Home: 0,
      End: steps.length - 1,
    }[event.key];
    if (target === undefined) return;
    event.preventDefault();
    goTo(target);
  };

  if (!step) return null;
  return (
    <div className="flex flex-col gap-3" onKeyDown={onKeyDown}>
      <div className="flex flex-col gap-3">
        {step.figures.map((figure, i) => (
          <FigureView key={figure.label} figure={figure} marks={marks?.[i] ?? 0} />
        ))}
      </div>
      {/* While it plays, a screen reader would fall behind, so only steps by hand are read out. */}
      <p aria-live={playing ? "off" : "polite"} className="min-h-15 max-w-prose">
        {step.text}
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <Button tooltip={playing ? "Stay on this step" : "Move through the steps"} onClick={toggle}>
          {playing ? "Pause" : atEnd ? "Play again" : "Play"}
        </Button>
        <Button
          tooltip="Left arrow key"
          disabled={atStart}
          onClick={() => {
            goTo(index - 1);
          }}
        >
          Back
        </Button>
        <Button
          tooltip="Right arrow key"
          disabled={atEnd}
          onClick={() => {
            goTo(index + 1);
          }}
        >
          Next
        </Button>
        <input
          type="range"
          aria-label="Step"
          aria-valuetext={`${String(index + 1)} of ${String(steps.length)}`}
          min={0}
          max={steps.length - 1}
          value={index}
          onChange={(event) => {
            goTo(Number(event.target.value));
          }}
          className="h-6 min-w-24 flex-1 accent-accent"
        />
        <span className="text-sm text-text-secondary tabular-nums">
          Step {index + 1} of {steps.length}
        </span>
      </div>
      <details>
        <summary className="w-fit cursor-pointer text-text-secondary hover:text-text">
          All steps as text
        </summary>
        <ol className="mt-2 flex max-w-prose list-decimal flex-col gap-1 pl-8">
          {steps.map(({ text }, i) => (
            <li key={i}>{text}</li>
          ))}
        </ol>
      </details>
    </div>
  );
}

/**
 * Plays a visualization step by step. Play, Back, Next and a slider move through it. The arrow keys, Home and End work
 * from every control. Nothing moves until the user starts it.
 */
export default function Player({ visualization }: { visualization: Visualization }) {
  const { title, legend, examples } = visualization;
  const heading = useId();
  const [exampleId, setExampleId] = useState(examples[0].id);
  const [speed, setSpeed] = useState<Speed>("normal");
  const example = examples.find(({ id }) => id === exampleId) ?? examples[0];
  return (
    <section
      aria-labelledby={heading}
      className="flex flex-col gap-3 rounded-md border border-border bg-surface p-4"
    >
      <div className="flex flex-wrap items-end justify-between gap-3">
        <p id={heading} className="py-1 text-lg font-semibold">
          {title}
        </p>
        <div className="flex flex-wrap items-end gap-2">
          {examples.length > 1 && (
            <Select
              label="Example"
              options={examples.map(({ id, label }) => ({ value: id, label }))}
              value={example.id}
              onValueChange={setExampleId}
            />
          )}
          <Select label="Speed" options={SPEED_OPTIONS} value={speed} onValueChange={setSpeed} />
        </div>
      </div>
      <ul aria-label="Legend" className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
        {(Object.entries(legend) as [Tone, string][]).map(([tone, meaning]) => (
          <li key={tone} className="flex items-center gap-2">
            <ToneSample tone={tone} />
            {meaning}
          </li>
        ))}
      </ul>
      <Steps key={example.id} example={example} speed={speed} />
    </section>
  );
}
