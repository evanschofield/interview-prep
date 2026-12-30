import { skipToken, useQuery } from "@tanstack/react-query";

import { api, type Schemas } from "../../api/client";
import { unwrap } from "../../shell/api";

interface PageHint {
  /** What the tutor does on this page. */
  scope: string;
  /** What to ask when the conversation is empty. */
  start: string;
}

/**
 * Explains what the tutor does on a page. It reads the page's own queries, so the text changes when a problem is solved.
 * This is only a description. The backend decides what the tutor may say.
 */
export function usePageHint({ page_type, page_id: slug }: Schemas["PageRef"]): PageHint {
  const problem = useQuery({
    queryKey: ["problem", slug],
    queryFn:
      page_type === "problem"
        ? ({ signal }) =>
            unwrap(api.GET("/problems/{slug}", { params: { path: { slug } }, signal }))
        : skipToken,
  }).data;
  const design = useQuery({
    queryKey: ["design-prompt", slug],
    queryFn:
      page_type === "design"
        ? ({ signal }) =>
            unwrap(api.GET("/design-prompts/{slug}", { params: { path: { slug } }, signal }))
        : skipToken,
  }).data;

  switch (page_type) {
    case "problem":
      return {
        scope:
          problem && (problem.status === "solved" || problem.solutions_viewed)
            ? "The tutor can discuss full solutions to this problem with you."
            : "The tutor guides you with questions and hints. It doesn't give the answer until you solve the problem or view the solutions.",
        start: "Ask about the statement, your code or a failed test. The tutor sees your code.",
      };
    case "design":
      return {
        scope:
          design?.status === "reviewed"
            ? "The tutor can discuss the rubric and the sample answer with you."
            : "The tutor asks questions about your design. It doesn't write the design before you finish your review.",
        start: "Ask about the requirements or a decision in your notes.",
      };
    case "rapid_fire":
      return {
        scope:
          "Until you answer, the tutor only explains the wording. Afterwards it can discuss the answer.",
        start: "Ask what a term in the question means.",
      };
    case "lesson":
      return {
        scope: "The tutor explains this lesson and can give new examples.",
        start: 'Ask a question, or select text in the lesson and choose "Ask about this".',
      };
    case "app":
      return {
        scope: "On this page, the tutor helps with study plans and with finding your way around.",
        start: "Ask what to study next or where to find something.",
      };
  }
}
