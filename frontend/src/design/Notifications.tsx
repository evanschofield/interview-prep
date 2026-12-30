import { Toast } from "@base-ui/react/toast";

import { IconButton } from "./Button";
import { CheckIcon, CloseIcon, ErrorIcon } from "./icons";
import { registerRegion, toastManager } from "./toast";

function ToastList() {
  const { toasts, close } = Toast.useToastManager();
  return toasts.map((item) => (
    <Toast.Root
      key={item.id}
      toast={item}
      className="flex items-start gap-2 rounded-md border border-control bg-raised py-1 pr-1 pl-3 data-limited:hidden"
    >
      {item.type === "error" && <ErrorIcon className="mt-2 size-4 text-error" />}
      {item.type === "success" && <CheckIcon className="mt-2 size-4 text-success" />}
      <Toast.Content className="min-w-0 flex-1 py-1.5">
        <Toast.Title render={<p />} />
      </Toast.Content>
      <IconButton
        label="Dismiss"
        icon={<CloseIcon />}
        onClick={() => {
          close(item.id);
        }}
      />
    </Toast.Root>
  ));
}

const registerPolite = (element: HTMLElement | null) => {
  registerRegion("polite", element);
};
const registerAssertive = (element: HTMLElement | null) => {
  registerRegion("assertive", element);
};

/** Shows toasts and holds the live regions. The shell renders it once. */
export function Notifications() {
  return (
    <>
      <div ref={registerPolite} aria-live="polite" className="sr-only" />
      <div ref={registerAssertive} aria-live="assertive" className="sr-only" />
      <Toast.Provider toastManager={toastManager} limit={3}>
        <Toast.Portal>
          <Toast.Viewport className="fixed bottom-4 left-4 z-50 flex w-80 max-w-[calc(100vw-2rem)] flex-col gap-2">
            <ToastList />
          </Toast.Viewport>
        </Toast.Portal>
      </Toast.Provider>
    </>
  );
}
