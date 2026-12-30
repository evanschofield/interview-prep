import type { QueryClient } from "@tanstack/react-query";

import { api, type Schemas } from "../../../api/client";
import { ApiError, unwrap } from "../../../shell/api";

type Language = Schemas["Language"];
type Codes = Schemas["CodeByLanguage"];

/** `idle` means that nothing has changed since the problem was opened. */
export type SaveState =
  { status: "idle" | "saving" | "saved" } | { status: "failed"; reason: string };

/** Where drafts are kept. Tests replace it. */
export interface DraftBackend {
  /** `leaving` lets the request finish after the page has closed. */
  save: (language: Language, code: string, leaving: boolean) => Promise<unknown>;
  remove: (language: Language) => Promise<unknown>;
}

const SAVE_DELAY = 800;
const RETRY_DELAY = 5_000;
// Browsers refuse larger bodies for requests that outlive the page.
const KEEPALIVE_LIMIT = 60_000;

/**
 * The code of one problem in every language. It saves changes shortly after the user stops typing, and keeps
 * trying when that fails. It lives outside React, so a failed save isn't lost when the user goes to another page.
 */
export class DraftStore {
  readonly #starter: Codes;
  readonly #codes: Codes;
  readonly #backend: DraftBackend;
  readonly #listeners = new Set<() => void>();
  /** Languages with changes that no request carries yet. */
  readonly #dirty = new Set<Language>();
  #state: SaveState = { status: "idle" };
  #timer: ReturnType<typeof setTimeout> | undefined;
  /** Requests run one after another, so an old save can't land after a newer one or after a reset. */
  #queue: Promise<void> = Promise.resolve();
  #running = 0;

  constructor(starter: Codes, drafts: Codes, backend: DraftBackend) {
    this.#starter = starter;
    this.#codes = { ...drafts };
    this.#backend = backend;
  }

  code(language: Language): string {
    return this.#codes[language] ?? this.starter(language);
  }

  starter(language: Language): string {
    return this.#starter[language] ?? "";
  }

  get state(): SaveState {
    return this.#state;
  }

  /** Whether some code exists only in this tab. */
  get unsaved(): boolean {
    return this.#dirty.size > 0 || this.#running > 0;
  }

  readonly subscribe = (listener: () => void): (() => void) => {
    this.#listeners.add(listener);
    return () => {
      this.#listeners.delete(listener);
    };
  };

  change(language: Language, code: string): void {
    if (code === this.code(language)) return;
    this.#codes[language] = code;
    this.#dirty.add(language);
    if (this.#state.status !== "failed") this.#state = { status: "saving" };
    this.#schedule(SAVE_DELAY);
    this.#notify();
  }

  /** Goes back to the starter code and deletes the draft. */
  reset(language: Language): void {
    this.#codes[language] = this.starter(language);
    this.#dirty.delete(language);
    this.#enqueue(language, () => this.#backend.remove(language));
  }

  /** Saves now. */
  flush(leaving = false): void {
    clearTimeout(this.#timer);
    for (const language of [...this.#dirty]) {
      this.#dirty.delete(language);
      const code = this.code(language);
      const save = () => this.#backend.save(language, code, leaving);
      // A page that is closing can't wait for its turn.
      if (leaving) void this.#run(language, save);
      else this.#enqueue(language, save);
    }
  }

  /** Resolves when no request is waiting. */
  async settled(): Promise<void> {
    await this.#queue;
  }

  #enqueue(language: Language, request: () => Promise<unknown>): void {
    this.#queue = this.#queue.then(() => this.#run(language, request));
  }

  async #run(language: Language, request: () => Promise<unknown>): Promise<void> {
    this.#running++;
    if (this.#state.status !== "failed") this.#set({ status: "saving" });
    try {
      await request();
      this.#running--;
      if (this.#dirty.size === 0 && this.#running === 0) this.#set({ status: "saved" });
    } catch (error) {
      this.#running--;
      // After a failed reset this saves the starter code instead, which has the same effect.
      this.#dirty.add(language);
      this.#set({
        status: "failed",
        reason: error instanceof Error ? error.message : "Unknown error.",
      });
      // The backend refused the code itself, so only a change can help.
      const refused = error instanceof ApiError && error.status < 500;
      if (!refused) this.#schedule(RETRY_DELAY);
    }
  }

  #schedule(delay: number): void {
    clearTimeout(this.#timer);
    this.#timer = setTimeout(() => {
      this.flush();
    }, delay);
  }

  #set(state: SaveState): void {
    this.#state = state;
    this.#notify();
  }

  #notify(): void {
    for (const listener of this.#listeners) listener();
  }
}

const stores = new WeakMap<QueryClient, Map<string, DraftStore>>();

function storesOf(client: QueryClient): Map<string, DraftStore> {
  let map = stores.get(client);
  if (!map) stores.set(client, (map = new Map<string, DraftStore>()));
  return map;
}

/** The code of a problem. Code that couldn't be saved on an earlier visit comes back. */
export function openDrafts(client: QueryClient, problem: Schemas["Problem"]): DraftStore {
  const { slug } = problem;
  const earlier = storesOf(client).get(slug);
  if (earlier?.unsaved) return earlier;

  // The cached problem is what the page starts from next time, so it must have the newest draft.
  const cache = (language: Language, code: string | undefined) => {
    client.setQueryData<Schemas["Problem"]>(["problem", slug], (old) => {
      if (!old) return old;
      const drafts = { ...old.drafts };
      if (code === undefined) Reflect.deleteProperty(drafts, language);
      else drafts[language] = code;
      return { ...old, drafts };
    });
  };
  return new DraftStore(problem.starter_code, problem.drafts, {
    save: (language, code, leaving) => {
      cache(language, code);
      return unwrap(
        api.PUT("/problems/{slug}/drafts/{language}", {
          params: { path: { slug, language } },
          body: { code },
          keepalive: leaving && new Blob([JSON.stringify({ code })]).size < KEEPALIVE_LIMIT,
        }),
      );
    },
    remove: (language) => {
      cache(language, undefined);
      return unwrap(
        api.DELETE("/problems/{slug}/drafts/{language}", { params: { path: { slug, language } } }),
      );
    },
  });
}

/** Lets `openDrafts` find the store again. */
export function keepDrafts(client: QueryClient, slug: string, store: DraftStore): void {
  storesOf(client).set(slug, store);
}
