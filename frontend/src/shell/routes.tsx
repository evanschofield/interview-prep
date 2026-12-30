import {
  createRootRoute,
  createRoute,
  createRouter,
  lazyRouteComponent,
  type RouterHistory,
} from "@tanstack/react-router";

import type { ComponentType } from "react";

import { NotFound, RouteError } from "./RouteStates";
import { Shell } from "./Shell";

/** The filters and sorting of the problem list. They live in the URL, so Back and links keep them. */
export interface ProblemSearch {
  q?: string;
  topic?: string;
  difficulty?: "easy" | "medium" | "hard";
  status?: "not_started" | "attempted" | "solved";
  /** Without a value, the list shows the core problems. */
  bank?: "core" | "community" | "all";
  /** A column ID, with a leading `-` for descending. */
  sort?: string;
}

function oneOf<Value extends string>(value: unknown, allowed: readonly Value[]): Value | undefined {
  return allowed.find((option) => option === value);
}

// The router parses search values as JSON, so a search for "42" arrives as a number.
function text(value: unknown): string | undefined {
  return (typeof value === "string" && value) || typeof value === "number"
    ? String(value).slice(0, 100)
    : undefined;
}

/** Drops anything in the URL that isn't a known filter. */
export function parseProblemSearch(search: Record<string, unknown>): ProblemSearch {
  const parsed = {
    q: text(search["q"]),
    topic: text(search["topic"]),
    difficulty: oneOf(search["difficulty"], ["easy", "medium", "hard"]),
    status: oneOf(search["status"], ["not_started", "attempted", "solved"]),
    bank: oneOf(search["bank"], ["core", "community", "all"]),
    sort: text(search["sort"]),
  };
  return Object.fromEntries(Object.entries(parsed).filter(([, value]) => value !== undefined));
}

// The explicit type keeps the route types from depending on the pages, which themselves use the route types.
const page = (load: () => Promise<{ default: ComponentType }>) => lazyRouteComponent(load);

const root = createRootRoute({ component: Shell });

// Every page is its own chunk. A page reads its params with getRouteApi("/problems/$slug").useParams().
const home = createRoute({
  getParentRoute: () => root,
  path: "/",
  component: page(() => import("../features/home")),
});
const problems = createRoute({
  getParentRoute: () => root,
  path: "/problems",
  validateSearch: parseProblemSearch,
  component: page(() => import("../features/coding/problems")),
});
const problem = createRoute({
  getParentRoute: () => root,
  path: "/problems/$slug",
  component: page(() => import("../features/coding/problem")),
});
const learn = createRoute({
  getParentRoute: () => root,
  path: "/learn",
  component: page(() => import("../features/learn")),
});
const lesson = createRoute({
  getParentRoute: () => root,
  path: "/learn/$slug",
  component: page(() => import("../features/learn/lesson")),
});
const systemDesign = createRoute({
  getParentRoute: () => root,
  path: "/system-design",
  component: page(() => import("../features/system-design")),
});
const designPrompt = createRoute({
  getParentRoute: () => root,
  path: "/system-design/$slug",
  component: page(() => import("../features/system-design/prompt")),
});
const rapidFire = createRoute({
  getParentRoute: () => root,
  path: "/rapid-fire",
  component: page(() => import("../features/rapid-fire")),
});
const progress = createRoute({
  getParentRoute: () => root,
  path: "/progress",
  component: page(() => import("../features/home/progress")),
});
const settings = createRoute({
  getParentRoute: () => root,
  path: "/settings",
  component: page(() => import("../features/settings")),
});
const about = createRoute({
  getParentRoute: () => root,
  path: "/about",
  component: page(() => import("./About")),
});

// Inline createRoute calls here would lose their types.
const routeTree = root.addChildren([
  home,
  problems,
  problem,
  learn,
  lesson,
  systemDesign,
  designPrompt,
  rapidFire,
  progress,
  settings,
  about,
]);

/** Creates the router. Tests pass a memory history. */
export function createAppRouter(history?: RouterHistory) {
  return createRouter({
    routeTree,
    ...(history ? { history } : {}),
    defaultPreload: "intent",
    defaultNotFoundComponent: NotFound,
    defaultErrorComponent: RouteError,
    scrollRestoration: true,
    scrollToTopSelectors: ["#main"],
  });
}

declare module "@tanstack/react-router" {
  interface Register {
    router: ReturnType<typeof createAppRouter>;
  }
}
