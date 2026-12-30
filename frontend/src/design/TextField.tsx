import { Field } from "@base-ui/react/field";
import type { ComponentProps, ReactNode } from "react";

import { cx } from "./cx";

interface FieldProps {
  label: string;
  /** Keeps the label for screen readers only. Use it when the purpose is clear from the layout. */
  hideLabel?: boolean;
  description?: string;
  /** Marks the field as invalid and explains how to fix it. */
  error?: string | undefined;
}

export type TextFieldProps = FieldProps &
  Omit<ComponentProps<"input">, "className" | "defaultValue"> & {
    defaultValue?: string;
    onValueChange?: (value: string) => void;
  };

export type TextAreaProps = FieldProps & Omit<ComponentProps<"textarea">, "className">;

/** The look of every control that opens or takes text. */
export const controlClasses =
  "w-full rounded-sm border border-control bg-background px-2 text-text placeholder:text-text-secondary disabled:cursor-not-allowed disabled:opacity-60 data-invalid:border-error";

function Frame({
  label,
  hideLabel = false,
  description,
  error,
  children,
}: FieldProps & { children: ReactNode }) {
  return (
    <Field.Root invalid={!!error} className="flex min-w-0 flex-col gap-1">
      <Field.Label className={hideLabel ? "sr-only" : "text-sm text-text-secondary"}>
        {label}
      </Field.Label>
      {children}
      {description && (
        <Field.Description className="text-sm text-text-secondary">{description}</Field.Description>
      )}
      {error && (
        <Field.Error match className="text-sm text-error">
          {error}
        </Field.Error>
      )}
    </Field.Root>
  );
}

/** A labeled line of text. */
export function TextField({
  label,
  hideLabel,
  description,
  error,
  onValueChange,
  ...props
}: TextFieldProps) {
  return (
    <Frame
      {...{ label, error }}
      {...(hideLabel && { hideLabel })}
      {...(description && { description })}
    >
      <Field.Control
        {...props}
        {...(onValueChange && {
          onValueChange: (value: string) => {
            onValueChange(value);
          },
        })}
        className={cx(controlClasses, "h-8")}
      />
    </Frame>
  );
}

/** A labeled text area, for notes and chat messages. */
export function TextArea({ label, hideLabel, description, error, ...props }: TextAreaProps) {
  return (
    <Frame
      {...{ label, error }}
      {...(hideLabel && { hideLabel })}
      {...(description && { description })}
    >
      <Field.Control
        render={<textarea rows={4} {...props} />}
        className={cx(controlClasses, "block resize-y py-1.5")}
      />
    </Frame>
  );
}
