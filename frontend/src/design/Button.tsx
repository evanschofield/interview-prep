import { Button as Base } from "@base-ui/react/button";
import type { ComponentProps, ReactNode } from "react";

import { cx } from "./cx";
import { ariaShortcut } from "./shortcuts";
import { Tooltip } from "./Tooltip";

/** `primary` is for the one main action on a page. `danger` is for an action that deletes data. */
export type ButtonVariant = "primary" | "secondary" | "quiet" | "danger";

const VARIANTS: Record<ButtonVariant, string> = {
  primary:
    "border-accent bg-accent font-semibold text-background hover:not-data-disabled:border-accent-hover hover:not-data-disabled:bg-accent-hover",
  secondary: "border-control bg-surface text-text hover:not-data-disabled:bg-raised",
  quiet:
    "border-transparent text-text-secondary hover:not-data-disabled:bg-raised hover:not-data-disabled:text-text aria-expanded:text-text",
  danger: "border-error bg-surface text-error hover:not-data-disabled:bg-raised",
};

const BASE =
  "inline-flex h-8 shrink-0 items-center justify-center gap-2 rounded-sm border whitespace-nowrap select-none data-disabled:cursor-not-allowed data-disabled:opacity-60";

/** Button styles for a router `Link`. Use `Button` for anything that isn't navigation. */
export function buttonClasses(variant: ButtonVariant = "secondary"): string {
  return cx(BASE, VARIANTS[variant], "px-3");
}

type NativeProps = Omit<ComponentProps<"button">, "className" | "children">;

export interface ButtonProps extends NativeProps {
  variant?: ButtonVariant;
  /** Blocks a second press while work runs. The button keeps focus. */
  pending?: boolean;
  /** Such as `Mod+Enter`. Shown in a tooltip. Register the key itself with `useShortcut`. */
  shortcut?: string;
  /** Tooltip text. Defaults to the shortcut alone. */
  tooltip?: string;
  children: ReactNode;
}

/** A text button. */
export function Button({
  variant = "secondary",
  pending = false,
  shortcut,
  tooltip,
  disabled = false,
  children,
  ...props
}: ButtonProps) {
  const button = (
    <Base
      {...props}
      disabled={disabled || pending}
      focusableWhenDisabled={pending || !!tooltip}
      aria-busy={pending || undefined}
      aria-keyshortcuts={shortcut && ariaShortcut(shortcut)}
      className={buttonClasses(variant)}
    >
      {children}
    </Base>
  );
  if (!shortcut && !tooltip) return button;
  return (
    <Tooltip content={tooltip} shortcut={shortcut}>
      {button}
    </Tooltip>
  );
}

export interface IconButtonProps extends NativeProps {
  /** Accessible name, also shown as the tooltip. */
  label: string;
  icon: ReactNode;
  shortcut?: string;
}

/** A square button with an icon. Use it only for familiar icons, such as close. */
export function IconButton({ label, icon, shortcut, ...props }: IconButtonProps) {
  return (
    <Tooltip content={label} shortcut={shortcut}>
      <Base
        {...props}
        aria-label={label}
        aria-keyshortcuts={shortcut && ariaShortcut(shortcut)}
        className={cx(BASE, VARIANTS.quiet, "w-8")}
      >
        {icon}
      </Base>
    </Tooltip>
  );
}
