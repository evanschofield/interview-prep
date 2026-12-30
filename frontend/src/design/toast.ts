import { Toast } from "@base-ui/react/toast";

export const toastManager = Toast.createToastManager<object>();

/** Kinds of toast. Only errors stay until the user dismisses them. */
export type ToastKind = "info" | "success" | "error";

/** Shows a short message about something that just happened, such as "Settings saved". Screen readers announce it. */
export function toast(message: string, kind: ToastKind = "info"): void {
  toastManager.add({
    title: message,
    type: kind,
    timeout: kind === "error" ? 0 : 5000,
  });
}

const regions = new Map<"polite" | "assertive", HTMLElement>();

export function registerRegion(kind: "polite" | "assertive", element: HTMLElement | null): void {
  if (element) regions.set(kind, element);
  else regions.delete(kind);
}

/**
 * Tells screen reader users about a change that is only visible on screen, such as "3 of 15 tests failed".
 * Use `assertive` only when the user must stop what they are doing.
 */
export function announce(message: string, urgency: "polite" | "assertive" = "polite"): void {
  const region = regions.get(urgency);
  if (!region) return;
  // A region must change to be read, so clear it first in case the same message comes twice.
  region.textContent = "";
  setTimeout(() => {
    region.textContent = message;
  }, 50);
}
