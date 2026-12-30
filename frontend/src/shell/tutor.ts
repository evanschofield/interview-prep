import { createContext, use, useEffect, useRef } from "react";

import type { Schemas } from "../api/client";

/** What the tutor panel knows about the page. */
export interface TutorPage extends Readonly<Schemas["PageRef"]> {
  /** Reads the code at the moment a message is sent. Only the problem page has it. */
  getCode?: () => Schemas["CodeRequest"];
}

export interface TutorSlot {
  page: TutorPage;
  isOpen: boolean;
  setOpen: (open: boolean) => void;
  /** Used by `useTutorPage`. */
  setPage: (page: TutorPage | undefined) => void;
}

export const TutorSlotContext = createContext<TutorSlot | undefined>(undefined);

/** The page that the tutor is on, and whether its panel is open. */
export function useTutorSlot(): TutorSlot {
  const slot = use(TutorSlotContext);
  if (!slot) throw new Error("useTutorSlot needs the app shell.");
  return slot;
}

/**
 * Overrides the page that the tutor sees. The shell already derives it from the route, so only two pages need this:
 * the problem page, to add `getCode`, and rapid fire, to name the current item.
 */
export function useTutorPage({ page_type, page_id, getCode }: TutorPage): void {
  const { setPage } = useTutorSlot();
  const latest = useRef(getCode);
  useEffect(() => {
    latest.current = getCode;
  });
  const hasCode = !!getCode;
  useEffect(() => {
    setPage({
      page_type,
      page_id,
      ...(hasCode
        ? {
            getCode: () => {
              if (!latest.current) throw new Error("The page no longer has code.");
              return latest.current();
            },
          }
        : {}),
    });
    return () => {
      setPage(undefined);
    };
  }, [setPage, page_type, page_id, hasCode]);
}
