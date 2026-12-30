import type { QueryClient } from "@tanstack/react-query";

import { api, type Schemas } from "../../api/client";
import { ApiError, unwrap } from "../../shell/api";
import type { SaveState } from "../coding/problem/drafts";
import { EMPTY_NOTES, type Notes, type StageId } from "./stages";

/** An Excalidraw scene. The generated type of the contract allows no properties in it. */
export type Canvas = Readonly<Record<string, unknown>> | null;

export interface Attempt {
  notes: Notes;
  canvas: Canvas;
}

/** `leaving` lets the request finish after the page has closed. */
export type SaveAttempt = (attempt: Attempt, leaving: boolean) => Promise<unknown>;

const SAVE_DELAY = 1_000;
const RETRY_DELAY = 5_000;
// Browsers refuse larger bodies for requests that outlive the page.
const KEEPALIVE_LIMIT = 60_000;

/**
 * The notes and canvas of one open attempt. It saves both shortly after a change and keeps trying when that fails. It
 * lives outside React, so a failed save isn't lost when the user goes to another page.
 */
export class AttemptStore {
  readonly #save: SaveAttempt;
  readonly #listeners = new Set<() => void>();
  #notes: Notes;
  /** Reads the canvas. A large canvas takes time to write out, so that happens only when it is saved. */
  #canvas: () => Canvas;
  #state: SaveState = { status: "idle" };
  #dirty = false;
  #running = 0;
  #timer: ReturnType<typeof setTimeout> | undefined;
  /** Requests run one after another, so an old save can't land after a newer one. */
  #queue: Promise<void> = Promise.resolve();

  constructor(attempt: Attempt | null, save: SaveAttempt) {
    this.#notes = attempt?.notes ?? EMPTY_NOTES;
    const canvas = attempt?.canvas ?? null;
    this.#canvas = () => canvas;
    this.#save = save;
  }

  get notes(): Notes {
    return this.#notes;
  }

  get state(): SaveState {
    return this.#state;
  }

  /** Whether something exists only in this tab. */
  get unsaved(): boolean {
    return this.#dirty || this.#running > 0;
  }

  readCanvas(): Canvas {
    return this.#canvas();
  }

  readonly subscribe = (listener: () => void): (() => void) => {
    this.#listeners.add(listener);
    return () => {
      this.#listeners.delete(listener);
    };
  };

  setNote(stage: StageId, text: string): void {
    if (text === this.#notes[stage]) return;
    this.#notes = { ...this.#notes, [stage]: text };
    this.#changed();
  }

  setCanvas(read: () => Canvas): void {
    this.#canvas = read;
    this.#changed();
  }

  /** Saves now. */
  flush(leaving = false): void {
    clearTimeout(this.#timer);
    if (!this.#dirty) return;
    this.#dirty = false;
    // A page that is closing can't wait for its turn.
    if (leaving) void this.#run(true);
    else this.#queue = this.#queue.then(() => this.#run(false));
  }

  /** Saves what is left, and says whether everything has arrived. */
  async finish(): Promise<boolean> {
    this.flush();
    await this.#queue;
    return !this.unsaved;
  }

  async #run(leaving: boolean): Promise<void> {
    this.#running++;
    if (this.#state.status !== "failed") this.#set({ status: "saving" });
    try {
      // Read at the last moment, so a save that had to wait sends the newest state.
      await this.#save({ notes: this.#notes, canvas: this.#canvas() }, leaving);
      this.#running--;
      if (!this.unsaved) this.#set({ status: "saved" });
    } catch (error) {
      this.#running--;
      this.#dirty = true;
      this.#set({
        status: "failed",
        reason: error instanceof Error ? error.message : "Unknown error.",
      });
      // The backend refused the content itself, so only a change can help.
      if (!(error instanceof ApiError && error.status < 500)) this.#schedule(RETRY_DELAY);
    }
  }

  #changed(): void {
    this.#dirty = true;
    if (this.#state.status !== "failed") this.#state = { status: "saving" };
    this.#schedule(SAVE_DELAY);
    this.#notify();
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

const stores = new WeakMap<QueryClient, Map<string, AttemptStore>>();

function storesOf(client: QueryClient): Map<string, AttemptStore> {
  let map = stores.get(client);
  if (!map) stores.set(client, (map = new Map<string, AttemptStore>()));
  return map;
}

/** An earlier attempt at this prompt that couldn't be saved yet. */
export function unsavedAttempt(client: QueryClient, slug: string): AttemptStore | undefined {
  const store = storesOf(client).get(slug);
  return store?.unsaved ? store : undefined;
}

/** The open attempt at a prompt. Work that couldn't be saved on an earlier visit comes back. */
export function openAttempt(client: QueryClient, prompt: Schemas["DesignPrompt"]): AttemptStore {
  const { slug } = prompt;
  return (
    unsavedAttempt(client, slug) ??
    new AttemptStore(prompt.attempt, async (current, leaving) => {
      const attempt = current as Schemas["DesignAttempt"];
      const size = leaving ? new Blob([JSON.stringify(attempt)]).size : 0;
      await unwrap(
        api.PUT("/design-prompts/{slug}/attempt", {
          params: { path: { slug } },
          body: attempt,
          keepalive: leaving && size < KEEPALIVE_LIMIT,
        }),
      );
      // The page starts from the cached prompt next time.
      client.setQueryData<Schemas["DesignPrompt"]>(
        ["design-prompt", slug],
        (old) => old && { ...old, status: "in_progress", attempt },
      );
      void client.invalidateQueries({ queryKey: ["design-prompts"] });
      void client.invalidateQueries({ queryKey: ["home"] });
    })
  );
}

/** Lets `openAttempt` find the store again. */
export function keepAttempt(client: QueryClient, slug: string, store: AttemptStore): void {
  storesOf(client).set(slug, store);
}
