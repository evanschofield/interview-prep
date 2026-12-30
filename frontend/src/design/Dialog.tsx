import { AlertDialog } from "@base-ui/react/alert-dialog";
import { Dialog as Base } from "@base-ui/react/dialog";
import { useRef, type ReactNode } from "react";

import { Button, IconButton } from "./Button";
import { cx } from "./cx";
import { CloseIcon } from "./icons";

const BACKDROP = "fixed inset-0 z-40 bg-background opacity-75";
const POPUP =
  "fixed left-1/2 z-40 flex max-w-[calc(100vw-2rem)] -translate-x-1/2 flex-col rounded-md border border-control bg-surface text-text outline-none";

export interface DialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  /** Hides the title row, for a dialog that is only a search box. The title stays its accessible name. */
  hideTitle?: boolean;
  description?: string;
  children?: ReactNode;
  /** Buttons at the bottom, with the main action last. */
  footer?: ReactNode;
}

/** A modal dialog. Focus stays inside and returns to where it was when the dialog closes. */
export function Dialog({
  open,
  onOpenChange,
  title,
  hideTitle = false,
  description,
  children,
  footer,
}: DialogProps) {
  const body = useRef<HTMLDivElement>(null);
  return (
    <Base.Root
      open={open}
      onOpenChange={(next) => {
        onOpenChange(next);
      }}
    >
      <Base.Portal>
        <Base.Backdrop className={BACKDROP} />
        <Base.Popup
          // Start in the content. The close button comes first in the page but is rarely what the user wants.
          initialFocus={() =>
            body.current?.querySelector<HTMLElement>("input, textarea, select, button, a[href]") ??
            true
          }
          className={cx(POPUP, "top-[12vh] max-h-[76vh] w-160")}
        >
          <div
            className={
              hideTitle
                ? "sr-only"
                : "flex items-center justify-between gap-4 border-b border-border py-2 pr-2 pl-4"
            }
          >
            <Base.Title className="text-lg font-semibold">{title}</Base.Title>
            {!hideTitle && (
              <IconButton
                label="Close"
                icon={<CloseIcon />}
                onClick={() => {
                  onOpenChange(false);
                }}
              />
            )}
          </div>
          {description && (
            <Base.Description className="px-4 pt-3 text-text-secondary">
              {description}
            </Base.Description>
          )}
          <div ref={body} className={cx("min-h-0 overflow-auto", !hideTitle && "p-4")}>
            {children}
          </div>
          {footer && (
            <div className="flex justify-end gap-2 border-t border-border px-4 py-3">{footer}</div>
          )}
        </Base.Popup>
      </Base.Portal>
    </Base.Root>
  );
}

export interface ConfirmDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** The question, such as "View solutions?" */
  title: string;
  description: string;
  /** The action, such as "View solutions". Never "OK" or "Yes". */
  confirmLabel: string;
  /** Use for an action that deletes data. */
  danger?: boolean;
  onConfirm: () => void;
}

/** Asks before an action that can't be undone. Cancel has focus first, and a click outside doesn't close it. */
export function ConfirmDialog({
  open,
  onOpenChange,
  title,
  description,
  confirmLabel,
  danger = false,
  onConfirm,
}: ConfirmDialogProps) {
  const cancel = useRef<HTMLButtonElement>(null);
  const close = () => {
    onOpenChange(false);
  };
  return (
    <AlertDialog.Root
      open={open}
      onOpenChange={(next) => {
        onOpenChange(next);
      }}
    >
      <AlertDialog.Portal>
        <AlertDialog.Backdrop className={BACKDROP} />
        <AlertDialog.Popup
          initialFocus={cancel}
          className={cx(POPUP, "top-[24vh] w-104 gap-2 p-4")}
        >
          <AlertDialog.Title className="text-lg font-semibold">{title}</AlertDialog.Title>
          <AlertDialog.Description className="text-text-secondary">
            {description}
          </AlertDialog.Description>
          <div className="mt-3 flex justify-end gap-2">
            <Button ref={cancel} onClick={close}>
              Cancel
            </Button>
            <Button
              variant={danger ? "danger" : "primary"}
              onClick={() => {
                close();
                onConfirm();
              }}
            >
              {confirmLabel}
            </Button>
          </div>
        </AlertDialog.Popup>
      </AlertDialog.Portal>
    </AlertDialog.Root>
  );
}
