import type { Schemas } from "../../../api/client";
import type { ProblemSearch } from "../../../shell/routes";

type Row = Schemas["ProblemSummary"];

/** The problems of the selected bank. Core is the default. */
export function inBank(problems: readonly Row[], bank: ProblemSearch["bank"] = "core"): Row[] {
  return problems.filter((row) => bank === "all" || row.bank === bank);
}

/** Applies every filter but the bank. Each word of the search must be in the title. */
export function filterProblems(problems: readonly Row[], search: ProblemSearch): Row[] {
  const words = (search.q ?? "").toLowerCase().split(/\s+/).filter(Boolean);
  return problems.filter((row) => {
    const title = row.title.toLowerCase();
    return (
      (!search.topic || row.topics.includes(search.topic)) &&
      (!search.difficulty || row.difficulty === search.difficulty) &&
      (!search.status || row.status === search.status) &&
      words.every((word) => title.includes(word))
    );
  });
}

const STATUS_ORDER: readonly Row["status"][] = ["not_started", "attempted", "solved"];

/** Sorts new problems before attempted and solved ones, and viewed solutions last within each group. */
export function statusRank(row: Row): number {
  return STATUS_ORDER.indexOf(row.status) * 2 + Number(row.solutions_viewed);
}
