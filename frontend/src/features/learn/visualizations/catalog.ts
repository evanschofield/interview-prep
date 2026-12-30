import { arrayVisualizations } from "./arrays";
import { graphVisualizations } from "./graphs";
import type { Visualization } from "./model";
import { structureVisualizations } from "./structures";
import { treeVisualizations } from "./trees";

/** Every visualization by the slug that lessons use in `visualization`. See docs/reference/content-plan.md. */
const CATALOG = new Map<string, Visualization>(
  [arrayVisualizations, graphVisualizations, treeVisualizations, structureVisualizations].flatMap(
    (group) => Object.entries(group),
  ),
);

/** Every known slug. */
export const VISUALIZATION_SLUGS: readonly string[] = [...CATALOG.keys()];

export function findVisualization(slug: string): Visualization | undefined {
  return CATALOG.get(slug);
}
