import { closeBrackets, closeBracketsKeymap } from "@codemirror/autocomplete";
import { defaultKeymap, history, historyKeymap, indentWithTab } from "@codemirror/commands";
import { bracketMatching, indentOnInput } from "@codemirror/language";
import {
  highlightSelectionMatches,
  openSearchPanel,
  search,
  searchKeymap,
} from "@codemirror/search";
import { Compartment, EditorState, Prec, type ChangeDesc, type Extension } from "@codemirror/state";
import {
  drawSelection,
  dropCursor,
  EditorView,
  highlightActiveLine,
  highlightActiveLineGutter,
  highlightSpecialChars,
  keymap,
  lineNumbers,
  type ViewUpdate,
} from "@codemirror/view";

import type { Schemas } from "../../../../api/client";
import { editorTheme } from "../../../../design/codemirror";
import { toast } from "../../../../design/toast";
import { LANGUAGE_NAMES } from "../../languages";
import {
  activateHighlight,
  dropHighlights,
  highlightAt,
  highlightField,
  moveHighlight,
  showHighlights,
  type TutorHighlight,
} from "./highlights";
import { indentation, loadGrammar } from "./languages";

type Language = Schemas["Language"];

/** What the editor reports. */
export interface EditorEvents {
  onChange: (language: Language, code: string) => void;
  /** The text of these highlights changed, or they were removed. */
  onHighlightsLost: (ids: readonly string[]) => void;
  /** The user clicked a highlight, or moved the cursor into it with the keyboard. */
  onHighlightSelect: (id: string, how: "click" | "cursor") => void;
}

export interface EditorOptions {
  language: Language;
  fontSize: number;
  vim: boolean;
  /** The ID of the element that explains how to leave the editor with the keyboard. */
  describedBy: string;
}

/** The code at one moment, and a way to place highlights that were made for it. */
export interface Snapshot {
  code: string;
  /** Shows those highlights whose text is still the same. Returns the ones that it placed. */
  place: (highlights: readonly TutorHighlight[]) => TutorHighlight[];
}

function cspNonce(): Extension {
  const nonce = document.querySelector<HTMLMetaElement>('meta[name="csp-nonce"]')?.content;
  return nonce ? EditorView.cspNonce.of(nonce) : [];
}

/** What the shared editor theme doesn't cover: the search panel and Vim. */
const pageTheme = EditorView.theme({
  // The page draws the outline, because the gutter would hide a part of this one.
  "&.cm-focused": { outline: "none" },
  ".cm-panel.cm-search": {
    display: "flex",
    flexWrap: "wrap",
    alignItems: "center",
    gap: "4px 8px",
    padding: "6px 40px 6px 8px",
    "& br": { flexBasis: "100%", content: "''" },
    "& input, & button, & label": { margin: "0" },
    "& label": { display: "flex", alignItems: "center", gap: "4px", fontSize: "var(--text-sm)" },
    "& input[type=checkbox]": { accentColor: "var(--color-accent)" },
    "& .cm-textfield": { height: "26px", width: "160px" },
    "& [name=close]": {
      top: "6px",
      right: "8px",
      width: "26px",
      height: "26px",
      fontSize: "18px",
      color: "var(--color-text-secondary)",
      cursor: "pointer",
    },
  },
  ".cm-button": { height: "26px", padding: "0 8px", cursor: "pointer" },
  ".cm-button:hover": { background: "var(--color-selected)" },
  "&.cm-focused .cm-fat-cursor": {
    background: "var(--color-accent) !important",
    color: "var(--color-background) !important",
  },
  "&:not(.cm-focused) .cm-fat-cursor": {
    background: "none !important",
    outline: "1px solid var(--color-accent) !important",
    color: "transparent !important",
  },
  ".cm-vim-message": { color: "var(--color-error) !important" },
  ".cm-vim-panel, .cm-vim-panel input": {
    fontFamily: "var(--font-mono)",
    fontSize: "var(--text-sm)",
  },
});

const PHRASES = EditorState.phrases.of({
  next: "Next",
  previous: "Previous",
  all: "Select all",
  "match case": "Match case",
  regexp: "Regular expression",
  "by word": "Whole word",
  replace: "Replace",
  "replace all": "Replace all",
  close: "Close search",
});

const fontSizeTheme = (size: number) =>
  EditorView.theme({ "&": { fontSize: `${String(size)}px` } });

/** The CodeMirror view, with separate text, cursor and undo history for each language. */
export class EditorSession {
  readonly #view: EditorView;
  readonly #events: EditorEvents;
  readonly #read: (language: Language) => string;
  readonly #describedBy: string;
  readonly #states = new Map<Language, EditorState>();
  readonly #grammars = new Map<Language, Extension>();
  readonly #grammar = new Compartment();
  readonly #font = new Compartment();
  readonly #keys = new Compartment();
  /** Edits since each open snapshot. */
  readonly #tracked = new Set<{ changes: ChangeDesc | undefined }>();
  #language: Language;
  #fontSize: number;
  #vim = false;
  #vimExtension: Extension = [];
  #destroyed = false;

  constructor(
    parent: HTMLElement,
    read: (language: Language) => string,
    options: EditorOptions,
    events: EditorEvents,
  ) {
    this.#read = read;
    this.#events = events;
    this.#language = options.language;
    this.#fontSize = options.fontSize;
    this.#describedBy = options.describedBy;
    this.#view = new EditorView({ state: this.#create(options.language), parent });
    this.#loadGrammar(options.language);
    this.setVim(options.vim);
  }

  destroy(): void {
    this.#destroyed = true;
    this.#view.destroy();
  }

  setLanguage(language: Language): void {
    if (language === this.#language) return;
    // Highlights and running help requests are about the code in the old language.
    this.dismiss(this.#highlights().map(({ id }) => id));
    this.#tracked.clear();
    this.#states.set(this.#language, this.#view.state);
    this.#language = language;
    this.#view.setState(this.#states.get(language) ?? this.#create(language));
    // The options may have changed since this state was last on screen.
    this.#view.dispatch({
      effects: [
        this.#font.reconfigure(fontSizeTheme(this.#fontSize)),
        this.#keys.reconfigure(this.#vimExtension),
        this.#grammar.reconfigure(this.#grammars.get(language) ?? []),
      ],
    });
    this.#loadGrammar(language);
  }

  setFontSize(size: number): void {
    if (size === this.#fontSize) return;
    this.#fontSize = size;
    this.#view.dispatch({ effects: this.#font.reconfigure(fontSizeTheme(size)) });
  }

  setVim(on: boolean): void {
    if (on === this.#vim) return;
    this.#vim = on;
    const apply = (extension: Extension) => {
      this.#vimExtension = extension;
      this.#view.dispatch({ effects: this.#keys.reconfigure(extension) });
    };
    if (!on) {
      apply([]);
      return;
    }
    import("@replit/codemirror-vim").then(
      ({ vim }) => {
        if (this.#vim && !this.#destroyed) apply(vim({ status: true }));
      },
      () => {
        toast("Can't load the Vim keybindings. Reload the page to try again.", "error");
      },
    );
  }

  setActiveHighlight(id: string | undefined): void {
    this.#view.dispatch({ effects: activateHighlight.of(id) });
  }

  focus(): void {
    this.#view.focus();
  }

  openSearch(): void {
    openSearchPanel(this.#view);
  }

  /** Replaces all code. The user can undo it. */
  replace(code: string): void {
    this.#view.dispatch({
      changes: { from: 0, to: this.#view.state.doc.length, insert: code },
      selection: { anchor: 0 },
      scrollIntoView: true,
    });
  }

  goToLine(line: number, column = 1): void {
    const { doc } = this.#view.state;
    const target = doc.line(Math.min(Math.max(line, 1), doc.lines));
    this.#select(Math.min(target.from + Math.max(column, 1) - 1, target.to));
  }

  snapshot(): Snapshot {
    const code = this.#view.state.doc.toString();
    const tracker: { changes: ChangeDesc | undefined } = { changes: undefined };
    this.#tracked.add(tracker);
    return {
      code,
      place: (highlights) => {
        // The language changed while the answer was on its way.
        if (!this.#tracked.delete(tracker)) return [];
        const { doc } = this.#view.state;
        const placed = highlights.flatMap((highlight) => {
          if (code.slice(highlight.start, highlight.end) !== highlight.quote) return [];
          if (!tracker.changes) return highlight;
          return (
            moveHighlight(highlight, tracker.changes, (from, to) => doc.sliceString(from, to)) ?? []
          );
        });
        this.#view.dispatch({ effects: showHighlights.of(placed) });
        return placed;
      },
    };
  }

  dismiss(ids: readonly string[]): void {
    if (ids.length) this.#view.dispatch({ effects: dropHighlights.of(ids) });
  }

  /** Scrolls to a highlight and puts the cursor at its start. */
  reveal(id: string): void {
    const highlight = this.#highlights().find((item) => item.id === id);
    if (highlight) this.#select(highlight.start);
  }

  #highlights(): readonly TutorHighlight[] {
    return this.#view.state.field(highlightField).highlights;
  }

  #select(position: number): void {
    this.#view.dispatch({
      selection: { anchor: position },
      effects: EditorView.scrollIntoView(position, { y: "center" }),
    });
    this.#view.focus();
  }

  #loadGrammar(language: Language): void {
    if (this.#grammars.has(language)) return;
    loadGrammar(language).then(
      (grammar) => {
        this.#grammars.set(language, grammar);
        if (language === this.#language && !this.#destroyed)
          this.#view.dispatch({ effects: this.#grammar.reconfigure(grammar) });
      },
      () => {
        // Colors and indentation are missing, and everything else works.
      },
    );
  }

  #create(language: Language): EditorState {
    return EditorState.create({
      doc: this.#read(language),
      extensions: [
        // Vim must see each key before the other key bindings do.
        Prec.highest(this.#keys.of(this.#vimExtension)),
        cspNonce(),
        lineNumbers(),
        highlightActiveLineGutter(),
        highlightSpecialChars(),
        history(),
        drawSelection(),
        dropCursor(),
        EditorState.allowMultipleSelections.of(true),
        indentOnInput(),
        bracketMatching(),
        closeBrackets(),
        highlightActiveLine(),
        highlightSelectionMatches(),
        search({ top: true }),
        keymap.of([
          ...closeBracketsKeymap,
          ...defaultKeymap,
          ...searchKeymap,
          ...historyKeymap,
          indentWithTab,
        ]),
        indentation(language),
        this.#grammar.of(this.#grammars.get(language) ?? []),
        Prec.high(pageTheme),
        PHRASES,
        editorTheme,
        this.#font.of(fontSizeTheme(this.#fontSize)),
        highlightField,
        EditorView.contentAttributes.of({
          tabindex: "0",
          "aria-label": `Code editor, ${LANGUAGE_NAMES[language]}`,
          "aria-describedby": this.#describedBy,
        }),
        EditorView.domEventHandlers({
          click: (event, view) => {
            const mark = (event.target as Element).closest("[data-highlight-id]");
            const id = mark?.getAttribute("data-highlight-id");
            if (id && view.state.selection.main.empty) this.#events.onHighlightSelect(id, "click");
          },
        }),
        EditorView.updateListener.of((update) => {
          this.#onUpdate(update);
        }),
      ],
    });
  }

  #onUpdate(update: ViewUpdate): void {
    if (update.docChanged) {
      for (const tracker of this.#tracked)
        tracker.changes = tracker.changes?.composeDesc(update.changes.desc) ?? update.changes.desc;
      this.#events.onChange(this.#language, update.state.doc.toString());
    }
    const before = update.startState.field(highlightField).highlights;
    const after = update.state.field(highlightField).highlights;
    if (before !== after) {
      const lost = before.filter(({ id }) => !after.some((other) => other.id === id));
      if (lost.length) this.#events.onHighlightsLost(lost.map(({ id }) => id));
    }
    const byKeyboard =
      update.selectionSet &&
      !update.docChanged &&
      !update.transactions.some((transaction) => transaction.isUserEvent("select.pointer"));
    if (byKeyboard && update.state.selection.main.empty) {
      const { head } = update.state.selection.main;
      const highlight = highlightAt(update.state, head);
      if (
        highlight &&
        highlight !== highlightAt(update.startState, update.startState.selection.main.head)
      )
        this.#events.onHighlightSelect(highlight.id, "cursor");
    }
  }
}
