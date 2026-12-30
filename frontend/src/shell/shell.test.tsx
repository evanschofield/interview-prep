import { render } from "@testing-library/react";
import { useState } from "react";
import { expect, test } from "vitest";

import { ApiError, unwrap, UnreachableError } from "./api";
import { labelOf } from "./format";
import { parseProblemSearch } from "./routes";
import { tutorPageFor } from "./Shell";
import { TutorSlotContext, useTutorPage, type TutorPage } from "./tutor";

test("keeps only known filters from the URL", () => {
  expect(
    parseProblemSearch({ q: 42, topic: "trees", difficulty: "extreme", status: "solved", x: 1 }),
  ).toEqual({ q: "42", topic: "trees", status: "solved" });
  expect(parseProblemSearch({ q: "", bank: ["core"], sort: { a: 1 } })).toEqual({});
});

test.each([
  ["/", "app", "app"],
  ["/problems", "app", "app"],
  ["/problems/parcel-pair", "problem", "parcel-pair"],
  ["/learn/hash-tables", "lesson", "hash-tables"],
  ["/system-design/clinic-reminders", "design", "clinic-reminders"],
  ["/settings/anything", "app", "app"],
])("the tutor on %s gets %s %s", (path, page_type, page_id) => {
  expect(tutorPageFor(path)).toEqual({ page_type, page_id });
});

test("labels identifiers", () => {
  expect(labelOf("not_started")).toBe("Not started");
  expect(labelOf("binary-search")).toBe("Binary search");
});

test("unwrap tells backend errors from a missing backend", async () => {
  const response = (status: number) => new Response(null, { status });
  await expect(unwrap(Promise.resolve({ data: 1, response: response(200) }))).resolves.toBe(1);
  await expect(
    unwrap(
      Promise.resolve({
        error: { code: "solutions_locked", message: "Confirm first." },
        response: response(403),
      }),
    ),
  ).rejects.toEqual(new ApiError(403, { code: "solutions_locked", message: "Confirm first." }));
  await expect(
    unwrap(Promise.resolve({ error: "Bad gateway", response: response(502) })),
  ).rejects.toBeInstanceOf(UnreachableError);
  await expect(unwrap(Promise.reject(new TypeError("fetch")))).rejects.toBeInstanceOf(
    UnreachableError,
  );
  const abort = new DOMException("Stopped", "AbortError");
  await expect(unwrap(Promise.reject(abort))).rejects.toBe(abort);
});

test("a page gives the tutor its latest code and takes it back when it closes", () => {
  let current: TutorPage | undefined;
  function Slot({ code }: { code?: string }) {
    const [page, setPage] = useState<TutorPage>();
    current = page;
    return (
      <TutorSlotContext
        value={{
          page: { page_type: "app", page_id: "app" },
          isOpen: true,
          setOpen: () => undefined,
          setPage,
        }}
      >
        {code !== undefined && <CodePage code={code} />}
      </TutorSlotContext>
    );
  }
  function CodePage({ code }: { code: string }) {
    useTutorPage({
      page_type: "problem",
      page_id: "x",
      getCode: () => ({ language: "python", code }),
    });
    return null;
  }
  const { rerender } = render(<Slot code="a" />);
  const first = current;
  rerender(<Slot code="b" />);
  expect(current).toBe(first);
  expect(current?.getCode?.()).toEqual({ language: "python", code: "b" });
  rerender(<Slot />);
  expect(current).toBeUndefined();
});
