import { queryOptions } from "@tanstack/react-query";

import { api, type Schemas } from "../../api/client";
import { unwrap } from "../../shell/api";
import { labelOf } from "../../shell/format";

export const lessonsQuery = queryOptions({
  queryKey: ["lessons"],
  queryFn: ({ signal }) => unwrap(api.GET("/lessons", { signal })),
});

/** Groups lessons by section, in the order of the backend. */
export function bySection(
  lessons: readonly Schemas["LessonSummary"][],
): [string, Schemas["LessonSummary"][]][] {
  return [...Map.groupBy(lessons, (lesson) => lesson.section)];
}

/** The name of a section of `schemas/lesson.schema.json`. */
export function sectionName(section: string): string {
  if (section === "core-cs") return "Core computer science";
  return section === "interview" ? "The interview" : labelOf(section);
}
