import { Select as Base } from "@base-ui/react/select";

import { cx } from "./cx";
import { CheckIcon, ChevronDownIcon } from "./icons";
import { controlClasses } from "./TextField";

export interface SelectOption<Value extends string> {
  value: Value;
  label: string;
}

export interface SelectProps<Value extends string> {
  label: string;
  hideLabel?: boolean;
  options: readonly SelectOption<Value>[];
  value: Value;
  onValueChange: (value: Value) => void;
  disabled?: boolean;
}

/** Chooses one value from a short list. */
export function Select<Value extends string>({
  label,
  hideLabel = false,
  options,
  value,
  onValueChange,
  disabled = false,
}: SelectProps<Value>) {
  return (
    <Base.Root
      items={options}
      value={value}
      disabled={disabled}
      onValueChange={(next) => {
        if (next !== null) onValueChange(next);
      }}
    >
      <div className="flex min-w-0 flex-col gap-1">
        <Base.Label className={hideLabel ? "sr-only" : "text-sm text-text-secondary"}>
          {label}
        </Base.Label>
        <Base.Trigger
          className={cx(
            controlClasses,
            "flex h-8 items-center justify-between gap-2 text-left whitespace-nowrap hover:bg-surface",
          )}
        >
          <Base.Value />
          <Base.Icon className="text-text-secondary">
            <ChevronDownIcon />
          </Base.Icon>
        </Base.Trigger>
      </div>
      <Base.Portal>
        <Base.Positioner sideOffset={4} alignItemWithTrigger={false} className="z-50">
          <Base.Popup className="max-h-(--available-height) min-w-(--anchor-width) overflow-y-auto rounded-sm border border-control bg-raised py-1 outline-none">
            <Base.List className="outline-none">
              {options.map((option) => (
                <Base.Item key={option.value} value={option.value} className={itemClasses}>
                  <span className="w-4">
                    <Base.ItemIndicator>
                      <CheckIcon />
                    </Base.ItemIndicator>
                  </span>
                  <Base.ItemText>{option.label}</Base.ItemText>
                </Base.Item>
              ))}
            </Base.List>
          </Base.Popup>
        </Base.Positioner>
      </Base.Portal>
    </Base.Root>
  );
}

const itemClasses =
  "flex cursor-default items-center gap-2 px-2 py-1.5 outline-none select-none data-highlighted:bg-accent data-highlighted:text-background";
