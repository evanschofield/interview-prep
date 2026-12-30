import type { ReactNode } from "react";

import { Button } from "./Button";
import { ErrorIcon, WarningIcon } from "./icons";

function Notice({
  title,
  children,
  icon,
  role,
}: {
  title: string;
  children?: ReactNode;
  icon?: ReactNode;
  role?: "alert";
}) {
  return (
    <div role={role} className="flex max-w-prose items-start gap-2 py-4">
      {icon}
      <div className="flex flex-col items-start gap-2">
        <p className="font-semibold">{title}</p>
        {children}
      </div>
    </div>
  );
}

/** Says what is loading, such as "Loading problems". It appears after a short delay, so fast responses don't flash. */
export function LoadingState({ label }: { label: string }) {
  return (
    <p role="status" className="appear-late py-4 text-text-secondary">
      {label}
    </p>
  );
}

/** Says that there is nothing to show, why, and what to do about it. */
export function EmptyState({
  title,
  children,
  action,
}: {
  title: string;
  children?: ReactNode;
  action?: ReactNode;
}) {
  return (
    <Notice title={title}>
      {children && <p className="text-text-secondary">{children}</p>}
      {action}
    </Notice>
  );
}

interface RetryProps {
  onRetry?: (() => void) | undefined;
  retrying?: boolean;
}

/** Says what failed, with the reason from the backend. */
export function ErrorState({
  title,
  message,
  onRetry,
  retrying = false,
}: RetryProps & { title: string; message: string }) {
  return (
    <Notice role="alert" title={title} icon={<ErrorIcon className="mt-0.5 size-4 text-error" />}>
      <p className="text-text-secondary">{message}</p>
      {onRetry && (
        <Button onClick={onRetry} pending={retrying}>
          Try again
        </Button>
      )}
    </Notice>
  );
}

/** Says that the backend can't be reached. */
export function OfflineState({ onRetry, retrying = false }: RetryProps) {
  return (
    <Notice
      role="alert"
      title="This can't load while the backend is unreachable"
      icon={<WarningIcon className="mt-0.5 size-4 text-warning" />}
    >
      <p className="text-text-secondary">It loads by itself when the connection is back.</p>
      {onRetry && (
        <Button onClick={onRetry} pending={retrying}>
          Try again
        </Button>
      )}
    </Notice>
  );
}
