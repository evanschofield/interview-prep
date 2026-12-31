import { queryOptions, useQuery } from "@tanstack/react-query";

import { ErrorState, LoadingState } from "../../../design/States";
import type { AttemptStore } from "../attempt";

declare global {
  interface Window {
    EXCALIDRAW_ASSET_PATH?: string;
  }
}

// Excalidraw is large, so only an opened canvas loads it.
const canvasQuery = queryOptions({
  queryKey: ["canvas-module"],
  queryFn: async () => {
    // Excalidraw reads this once, when it loads. The build serves its fonts from there.
    window.EXCALIDRAW_ASSET_PATH = "/excalidraw/";
    return (await import("./Canvas")).default;
  },
  staleTime: Infinity,
  gcTime: Infinity,
  structuralSharing: false,
});

/** Loads the drawing board. If that fails, the notes stay usable. */
export function DesignCanvas({ store, visible }: { store: AttemptStore; visible: boolean }) {
  const module = useQuery(canvasQuery);
  if (module.data) {
    const Canvas = module.data;
    return <Canvas store={store} visible={visible} />;
  }
  return (
    <div className="px-4">
      {module.isError ? (
        <ErrorState
          title="Can't load the canvas"
          message="Your notes still work. Check that the app is running, then try again."
          onRetry={() => void module.refetch()}
          retrying={module.isFetching}
        />
      ) : (
        <LoadingState label="Loading the canvas" />
      )}
    </div>
  );
}
