import { useQuery } from "@tanstack/react-query";
import { useEffect, type ReactNode } from "react";

import { cx } from "../design/cx";
import { announce } from "../design/toast";
import { healthQuery } from "./api";

// The build puts the product name from config/app.json here. It serves until the backend answers.
const BUILT_IN_NAME = document.title;

/** The product name from the backend. */
export function useProductName(): string {
  return useQuery(healthQuery).data?.product_name ?? BUILT_IN_NAME;
}

export interface PageProps {
  /** The `h1` and the browser title. Leave it out until the name of the item is known. */
  title: string | undefined;
  /** Next to the title. */
  actions?: ReactNode;
  /**
   * `full` uses the whole width, `prose` is for reading, and `fill` also fits the window height without scrolling,
   * for split layouts and long tables.
   */
  layout?: "full" | "prose" | "fill";
  children: ReactNode;
}

/** The frame of every page: one heading, the browser title and even margins. */
export function Page({ title, actions, layout = "full", children }: PageProps) {
  const product = useProductName();
  useEffect(() => {
    document.title = title && title !== product ? `${title} - ${product}` : product;
  }, [title, product]);
  useEffect(() => {
    if (title) announce(title);
  }, [title]);

  return (
    <div
      className={cx(
        "flex flex-col gap-4 px-4 py-4 lg:px-6",
        layout === "prose" && "mx-auto max-w-[calc(var(--container-prose)+3rem)]",
        layout === "full" && "mx-auto max-w-280",
        layout === "fill" && "h-full min-h-0",
      )}
    >
      {(title ?? actions) && (
        <div className="flex min-h-8 shrink-0 flex-wrap items-center justify-between gap-2">
          {title && <h1 className="text-xl font-semibold">{title}</h1>}
          {actions && <div className="flex items-center gap-2">{actions}</div>}
        </div>
      )}
      {children}
    </div>
  );
}
