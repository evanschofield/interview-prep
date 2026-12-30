import { Fragment, type ReactNode } from "react";

/** Names and values in two aligned columns. */
export function DescriptionList({ items }: { items: readonly (readonly [string, ReactNode])[] }) {
  return (
    <dl className="grid grid-cols-[max-content_1fr] gap-x-6 gap-y-1">
      {items.map(([name, value]) => (
        <Fragment key={name}>
          <dt className="text-text-secondary">{name}</dt>
          <dd>{value}</dd>
        </Fragment>
      ))}
    </dl>
  );
}
