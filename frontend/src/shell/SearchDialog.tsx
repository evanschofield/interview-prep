import { Autocomplete } from "@base-ui/react/autocomplete";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { useEffect, useState } from "react";

import { api, type Schemas } from "../api/client";
import { Dialog } from "../design/Dialog";
import { SearchIcon } from "../design/icons";
import { unwrap } from "./api";

type Result = Schemas["SearchResult"];

const KINDS: Record<Result["kind"], string> = {
  lesson: "Lesson",
  problem: "Problem",
  design: "System design",
  term: "Term",
};

function useDebounced(value: string, milliseconds: number): string {
  const [debounced, setDebounced] = useState(value);
  useEffect(() => {
    const timer = setTimeout(() => {
      setDebounced(value);
    }, milliseconds);
    return () => {
      clearTimeout(timer);
    };
  }, [value, milliseconds]);
  return debounced;
}

/** Searches lessons, problems, prompts and terms. Arrow keys move through the results and Enter opens one. */
export default function SearchDialog({
  open,
  onOpenChange,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange} title="Search" hideTitle>
      <SearchBox
        onDone={() => {
          onOpenChange(false);
        }}
      />
    </Dialog>
  );
}

function SearchBox({ onDone }: { onDone: () => void }) {
  const navigate = useNavigate();
  const [text, setText] = useState("");
  const q = useDebounced(text.trim(), 120);
  const search = useQuery({
    queryKey: ["search", q],
    queryFn: ({ signal }) => unwrap(api.GET("/search", { params: { query: { q } }, signal })),
    enabled: q !== "",
    placeholderData: keepPreviousData,
  });
  const results = q && text.trim() ? (search.data ?? []) : [];

  const openResult = ({ kind, slug, anchor }: Result) => {
    onDone();
    const hash = anchor ? { hash: anchor } : {};
    if (kind === "problem") void navigate({ to: "/problems/$slug", params: { slug } });
    else if (kind === "design") void navigate({ to: "/system-design/$slug", params: { slug } });
    else void navigate({ to: "/learn/$slug", params: { slug }, ...hash });
  };

  let status = "Type to search lessons, problems, system design prompts and terms.";
  if (text.trim()) {
    if (search.isError) status = `Search failed. ${search.error.message}`;
    else if (search.data === undefined || q !== text.trim()) status = "Searching";
    else if (results.length === 0) status = `Nothing matches "${q}".`;
    else status = results.length === 1 ? "1 result" : `${String(results.length)} results`;
  }

  return (
    <Autocomplete.Root
      inline
      open
      items={results}
      filter={null}
      value={text}
      autoHighlight="always"
      itemToStringValue={(result: Result) => result.title}
      onValueChange={(value, details) => {
        // Choosing a result closes the dialog, so its title must not replace the text first.
        if (details.reason !== "item-press") setText(value);
      }}
    >
      <div className="flex items-center gap-2 border-b border-border px-4">
        <SearchIcon className="size-4 text-text-secondary" />
        <Autocomplete.Input
          aria-label="Search"
          placeholder="Search"
          maxLength={100}
          className="h-12 flex-1 bg-transparent text-lg outline-none placeholder:text-text-secondary"
        />
      </div>
      <Autocomplete.Status className="px-4 py-2 text-sm text-text-secondary">
        {status}
      </Autocomplete.Status>
      <Autocomplete.List className="pb-2 outline-none data-empty:hidden">
        {(result: Result) => (
          <Autocomplete.Item
            key={`${result.kind}/${result.slug}#${result.anchor ?? ""}`}
            value={result}
            onClick={() => {
              openResult(result);
            }}
            className="group grid cursor-default grid-cols-[1fr_auto] gap-x-4 px-4 py-2 data-highlighted:bg-accent data-highlighted:text-background"
          >
            <span className="truncate font-semibold">{result.title}</span>
            <span className="text-sm text-text-secondary group-data-highlighted:text-background">
              {KINDS[result.kind]}
            </span>
            <span className="col-span-2 truncate text-sm text-text-secondary group-data-highlighted:text-background">
              {result.snippet}
            </span>
          </Autocomplete.Item>
        )}
      </Autocomplete.List>
    </Autocomplete.Root>
  );
}
