import { Checkbox as BaseCheckbox } from "@base-ui/react/checkbox";
import { Switch as BaseSwitch } from "@base-ui/react/switch";
import { useId } from "react";

import { CheckIcon } from "./icons";

export interface ToggleProps {
  label: string;
  description?: string;
  checked: boolean;
  onCheckedChange: (checked: boolean) => void;
  disabled?: boolean;
}

function useToggle({
  label,
  description,
  checked,
  onCheckedChange,
  disabled = false,
}: ToggleProps) {
  const id = useId();
  return {
    root: {
      "aria-labelledby": `${id}-label`,
      ...(description ? { "aria-describedby": `${id}-description` } : {}),
      checked,
      disabled,
      onCheckedChange: (next: boolean) => {
        onCheckedChange(next);
      },
    },
    text: (
      <span className="flex flex-col">
        <span id={`${id}-label`}>{label}</span>
        {description && (
          <span id={`${id}-description`} className="text-sm text-text-secondary">
            {description}
          </span>
        )}
      </span>
    ),
  };
}

const LABEL = "flex w-fit items-start gap-2 has-data-disabled:opacity-60";

/** Selects an item or a filter. */
export function Checkbox(props: ToggleProps) {
  const { root, text } = useToggle(props);
  return (
    <label className={LABEL}>
      <BaseCheckbox.Root
        {...root}
        className="mt-0.5 flex size-4 shrink-0 items-center justify-center rounded-sm border border-control bg-background data-checked:border-accent data-checked:bg-accent"
      >
        <BaseCheckbox.Indicator className="text-background">
          <CheckIcon className="size-3.5" />
        </BaseCheckbox.Indicator>
      </BaseCheckbox.Root>
      {text}
    </label>
  );
}

/** Turns a setting on or off right away. */
export function Switch(props: ToggleProps) {
  const { root, text } = useToggle(props);
  return (
    <label className={LABEL}>
      <BaseSwitch.Root
        {...root}
        className="flex h-5 w-9 shrink-0 items-center rounded-md border border-control bg-background px-0.5 data-checked:border-accent data-checked:bg-accent"
      >
        <BaseSwitch.Thumb className="size-3.5 rounded-sm bg-text-secondary transition-[translate] duration-100 data-checked:translate-x-4 data-checked:bg-background" />
      </BaseSwitch.Root>
      {text}
    </label>
  );
}
