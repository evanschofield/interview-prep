import {
  cells,
  type Figure,
  type FigureEdge,
  type FigureNode,
  type Step,
  type Tone,
  type Visualization,
} from "./model";

/** A graph with a fixed place for each node. */
export interface Graph {
  nodes: { id: string; x: number; y: number }[];
  edges: { from: string; to: string; weight?: number }[];
  directed?: boolean;
}

const WIDTH = 440;
const HEIGHT = 210;

const NETWORK: Graph = {
  nodes: [
    { id: "A", x: 40, y: 100 },
    { id: "B", x: 145, y: 35 },
    { id: "C", x: 145, y: 160 },
    { id: "D", x: 270, y: 35 },
    { id: "E", x: 270, y: 160 },
    { id: "F", x: 395, y: 100 },
  ],
  edges: [
    { from: "A", to: "B" },
    { from: "A", to: "C" },
    { from: "B", to: "D" },
    { from: "C", to: "D" },
    { from: "C", to: "E" },
    { from: "D", to: "F" },
  ],
};

const ROADS: Graph = {
  nodes: [
    { id: "A", x: 110, y: 35 },
    { id: "B", x: 40, y: 165 },
    { id: "C", x: 185, y: 110 },
    { id: "D", x: 290, y: 35 },
    { id: "E", x: 290, y: 165 },
    { id: "F", x: 400, y: 100 },
  ],
  edges: [
    { from: "A", to: "B", weight: 3 },
    { from: "A", to: "C", weight: 9 },
    { from: "B", to: "C", weight: 4 },
    { from: "B", to: "E", weight: 11 },
    { from: "C", to: "D", weight: 6 },
    { from: "C", to: "E", weight: 5 },
    { from: "D", to: "F", weight: 8 },
    { from: "E", to: "F", weight: 2 },
  ],
};

const TASKS: Graph = {
  directed: true,
  nodes: NETWORK.nodes,
  edges: [
    { from: "A", to: "B" },
    { from: "A", to: "C" },
    { from: "C", to: "B" },
    { from: "B", to: "D" },
    { from: "C", to: "E" },
    { from: "E", to: "D" },
    { from: "D", to: "F" },
    { from: "E", to: "F" },
  ],
};

/** The neighbors of a node in alphabetical order, with the weight of the edge. */
function neighbors(graph: Graph, id: string): { id: string; weight: number }[] {
  return graph.edges
    .flatMap(({ from, to, weight = 1 }) =>
      from === id
        ? [{ id: to, weight }]
        : to === id && !graph.directed
          ? [{ id: from, weight }]
          : [],
    )
    .sort((a, b) => a.id.localeCompare(b.id));
}

const edgeKey = (a: string, b: string) => [a, b].sort().join("-");

function draw(
  graph: Graph,
  tone: (id: string) => Tone | undefined,
  used: ReadonlySet<string>,
  note?: (id: string) => string,
): Figure {
  return {
    kind: "graph",
    label: "Graph",
    width: WIDTH,
    height: HEIGHT,
    nodes: graph.nodes.map((node): FigureNode => ({
      ...node,
      tone: tone(node.id),
      note: note?.(node.id),
    })),
    edges: graph.edges.map((edge): FigureEdge => ({
      ...edge,
      directed: graph.directed,
      tone: used.has(edgeKey(edge.from, edge.to)) ? "chosen" : undefined,
    })),
  };
}

const list = (ids: readonly string[]) =>
  ids.length < 2 ? ids.join("") : `${ids.slice(0, -1).join(", ")} and ${ids.at(-1) ?? ""}`;

/** Breadth-first search with a queue. */
export function breadthFirst(graph: Graph, start: string): Step[] {
  const steps: Step[] = [];
  const distance = new Map([[start, 0]]);
  const queue = [start];
  const used = new Set<string>();
  const order: string[] = [];
  const show = (text: string, current?: string) =>
    steps.push({
      text,
      figures: [
        draw(
          graph,
          (id) => (id === current ? "active" : distance.has(id) ? "chosen" : undefined),
          used,
          (id) => (distance.has(id) ? `distance ${String(distance.get(id))}` : ""),
        ),
        { kind: "cells", label: "Queue, front first", cells: cells(queue) },
        { kind: "cells", label: "Finished", cells: cells(order) },
      ],
    });
  show(`Mark ${start} as seen and put it in the queue.`);
  for (let node = queue.shift(); node !== undefined; node = queue.shift()) {
    const next = neighbors(graph, node).filter(({ id }) => !distance.has(id));
    show(`Take ${node} from the front of the queue.`, node);
    for (const { id } of next) {
      distance.set(id, (distance.get(node) ?? 0) + 1);
      used.add(edgeKey(node, id));
      queue.push(id);
    }
    order.push(node);
    show(
      next.length
        ? `${node} leads to ${list(next.map(({ id }) => id))} for the first time. Mark and queue ${next.length > 1 ? "them" : "it"}, one step farther than ${node}.`
        : `Every neighbor of ${node} is already seen, so nothing joins the queue.`,
      node,
    );
  }
  show("The queue is empty. Each distance is the smallest number of edges from the start.");
  return steps;
}

/** Depth-first search with the call stack of the recursive version. */
export function depthFirst(graph: Graph, start: string): Step[] {
  const steps: Step[] = [];
  const seen = new Set<string>();
  const stack: string[] = [];
  const used = new Set<string>();
  const order: string[] = [];
  const show = (text: string) =>
    steps.push({
      text,
      figures: [
        draw(
          graph,
          (id) =>
            id === stack.at(-1)
              ? "active"
              : stack.includes(id)
                ? "chosen"
                : seen.has(id)
                  ? "muted"
                  : undefined,
          used,
        ),
        { kind: "cells", label: "Call stack, newest last", cells: cells(stack) },
        { kind: "cells", label: "Order of the first visit", cells: cells(order) },
      ],
    });
  const visit = (node: string) => {
    seen.add(node);
    stack.push(node);
    order.push(node);
    show(
      stack.length === 1
        ? `Start at ${node} and mark it as seen.`
        : `Go to ${node} right away and mark it as seen.`,
    );
    for (const { id } of neighbors(graph, node)) {
      if (seen.has(id)) continue;
      used.add(edgeKey(node, id));
      visit(id);
    }
    stack.pop();
    const parent = stack.at(-1);
    show(
      parent
        ? `${node} has no unseen neighbor left. Go back to ${parent}.`
        : `${node} has no unseen neighbor left, and the stack is empty. The search is finished.`,
    );
  };
  visit(start);
  return steps;
}

/** Topological sort by removing nodes without incoming edges (Kahn). */
export function topologicalSort(graph: Graph): Step[] {
  const steps: Step[] = [];
  const incoming = new Map(
    graph.nodes.map(({ id }) => [id, graph.edges.filter(({ to }) => to === id).length]),
  );
  const ready = graph.nodes.map(({ id }) => id).filter((id) => incoming.get(id) === 0);
  const order: string[] = [];
  const used = new Set<string>();
  const show = (text: string, current?: string) =>
    steps.push({
      text,
      figures: [
        draw(
          graph,
          (id) =>
            id === current
              ? "active"
              : order.includes(id)
                ? "muted"
                : ready.includes(id)
                  ? "chosen"
                  : undefined,
          used,
          (id) => (order.includes(id) ? "" : `needs ${String(incoming.get(id))}`),
        ),
        { kind: "cells", label: "Ready", cells: cells(ready) },
        { kind: "cells", label: "Order", cells: cells(order) },
      ],
    });
  show(
    `Count the incoming edges of each node. ${list(ready)} ${ready.length === 1 ? "has" : "have"} none and can go first.`,
  );
  for (let node = ready.shift(); node !== undefined; node = ready.shift()) {
    order.push(node);
    const freed: string[] = [];
    const next = neighbors(graph, node);
    for (const { id } of next) {
      const left = (incoming.get(id) ?? 0) - 1;
      incoming.set(id, left);
      used.add(edgeKey(node, id));
      if (left === 0) freed.push(id);
    }
    ready.push(...freed);
    const counts = next.length
      ? `Lower the count of ${list(next.map(({ id }) => id))}.`
      : "No edges leave it.";
    show(
      `Add ${node} to the order. ${counts}${freed.length ? ` ${list(freed)} ${freed.length === 1 ? "is" : "are"} now ready.` : ""}`,
      node,
    );
  }
  show(
    order.length === graph.nodes.length
      ? "Every node is in the order, and every edge points forward."
      : "Some nodes never became ready, so the graph has a cycle and no such order exists.",
  );
  return steps;
}

/** Dijkstra's algorithm for shortest paths from one node. */
export function dijkstra(graph: Graph, start: string): Step[] {
  const steps: Step[] = [];
  const distance = new Map([[start, 0]]);
  const previous = new Map<string, string>();
  const settled = new Set<string>();
  const waiting = () =>
    [...distance]
      .filter(([id]) => !settled.has(id))
      .sort((a, b) => a[1] - b[1] || a[0].localeCompare(b[0]));
  const show = (text: string, current?: string) =>
    steps.push({
      text,
      figures: [
        draw(
          graph,
          (id) => (id === current ? "active" : settled.has(id) ? "chosen" : undefined),
          new Set([...previous].map(([a, b]) => edgeKey(a, b))),
          (id) => (distance.has(id) ? String(distance.get(id)) : "unknown"),
        ),
        {
          kind: "cells",
          label: "Waiting, nearest first",
          cells: cells(waiting().map(([id, d]) => `${id} ${String(d)}`)),
        },
      ],
    });
  show(`The distance to ${start} is 0. All others are unknown.`);
  for (let next = waiting()[0]; next; next = waiting()[0]) {
    const [node, d] = next;
    settled.add(node);
    show(
      `${node} is the nearest waiting node, so its distance ${String(d)} is final. No edge has a negative weight, so a longer way around can't be shorter.`,
      node,
    );
    for (const { id, weight } of neighbors(graph, node)) {
      if (settled.has(id)) continue;
      const old = distance.get(id);
      const candidate = d + weight;
      const sum = `${String(d)} + ${String(weight)} = ${String(candidate)}`;
      if (old !== undefined && old <= candidate) {
        show(`Through ${node}, ${id} costs ${sum}. ${String(old)} is already as good.`, node);
        continue;
      }
      distance.set(id, candidate);
      previous.set(id, node);
      show(
        `Through ${node}, ${id} costs ${sum}. ${old === undefined ? "That is the first known way." : `That is better than ${String(old)}.`}`,
        node,
      );
    }
  }
  show("Every distance is final. The marked edges are the shortest paths.");
  return steps;
}

/** The graphs of the figures, for tests. */
export const GRAPHS = { NETWORK, ROADS, TASKS };

export const graphVisualizations: Record<string, Visualization> = {
  "breadth-first-search": {
    title: "Breadth-first search",
    legend: { active: "Current node", chosen: "Seen" },
    examples: [{ id: "bfs", label: "From A", steps: () => breadthFirst(NETWORK, "A") }],
  },
  "depth-first-search": {
    title: "Depth-first search",
    legend: { active: "Current node", chosen: "On the call stack", muted: "Finished" },
    examples: [{ id: "dfs", label: "From A", steps: () => depthFirst(NETWORK, "A") }],
  },
  "topological-sort": {
    title: "Topological sort",
    legend: { active: "Taken now", chosen: "Ready", muted: "In the order" },
    examples: [{ id: "tasks", label: "6 tasks", steps: () => topologicalSort(TASKS) }],
  },
  dijkstra: {
    title: "Dijkstra's algorithm",
    legend: { active: "Current node", chosen: "Final distance" },
    examples: [{ id: "roads", label: "From A", steps: () => dijkstra(ROADS, "A") }],
  },
};
