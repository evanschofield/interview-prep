import { Tabs as Base } from "@base-ui/react/tabs";
import type { ReactNode } from "react";

export interface TabItem<Id extends string> {
  id: Id;
  label: ReactNode;
  content: ReactNode;
  /** Keeps the content mounted while hidden, for example to keep scroll position or a draft. */
  keepMounted?: boolean;
}

export interface TabsProps<Id extends string> {
  /** Accessible name of the tab list. */
  label: string;
  tabs: readonly TabItem<Id>[];
  /** Omit both for uncontrolled tabs that start on the first one. */
  value?: Id;
  onValueChange?: (id: Id) => void;
  /** Controls at the right end of the tab row. */
  actions?: ReactNode;
}

/** Tabs that fill their container. Each panel scrolls on its own. */
export function Tabs<Id extends string>({
  label,
  tabs,
  value,
  onValueChange,
  actions,
}: TabsProps<Id>) {
  return (
    <Base.Root
      {...(value === undefined ? { defaultValue: tabs[0]?.id } : { value })}
      onValueChange={(next) => onValueChange?.(next as Id)}
      className="flex h-full min-h-0 flex-col"
    >
      <div className="flex shrink-0 items-center justify-between gap-2 border-b border-border px-2">
        <Base.List aria-label={label} activateOnFocus className="flex">
          {tabs.map((tab) => (
            <Base.Tab
              key={tab.id}
              value={tab.id}
              className="-mb-px h-9 border-b-2 border-transparent px-3 text-text-secondary -outline-offset-2 hover:text-text data-active:border-accent data-active:text-text"
            >
              {tab.label}
            </Base.Tab>
          ))}
        </Base.List>
        {actions && <div className="flex items-center gap-1">{actions}</div>}
      </div>
      {tabs.map((tab) => (
        <Base.Panel
          key={tab.id}
          value={tab.id}
          keepMounted={tab.keepMounted ?? false}
          className="min-h-0 flex-1 overflow-auto -outline-offset-2"
        >
          {tab.content}
        </Base.Panel>
      ))}
    </Base.Root>
  );
}
