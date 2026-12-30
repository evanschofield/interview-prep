# Design system

Tokens are in [`../styles.css`](../styles.css). Import each component from its own file, such as `../../design/Button`. There is no index file, because one would pull Markdown and CodeMirror into the first download.

To see every component, run `npm run dev:mock` and open `/src/design/gallery/index.html`. The build doesn't include that page.

## Rules

- Style with Tailwind classes built from the tokens. The default colors, type sizes, radii and shadows are removed, so `bg-blue-500` or `shadow-lg` does nothing.
- Use `border` for lines between areas and `control` for the outline of anything the user can operate.
- Use `accent` for links, focus, selection and one primary button per page. Use `success`, `warning` and `error` only for status, with text or an icon.
- Size layouts by the page area, not the window, because the tutor panel takes width from the page. `main` is a container, so write `@3xl:grid-cols-2`, not `lg:grid-cols-2`.
- Put a link in the first column of a table to open a row. Don't make the row clickable.
- Write button text as an action: "Submit", "Clear filters".

## Components

| File              | Exports                                                    | Notes                                                                                                                                                                                             |
| ----------------- | ---------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `Button`          | `Button`, `IconButton`, `buttonClasses(variant)`           | Variants are `primary`, `secondary`, `quiet` and `danger`. `pending` blocks a second press and keeps focus. `shortcut="Mod+Enter"` shows a tooltip only. Use `buttonClasses` for a router `Link`. |
| `shortcuts`       | `useShortcut(keys, handler, enabled?)`, `Shortcut`         | `Mod` is Command on macOS and Ctrl elsewhere. The handler runs before the editor sees the key.                                                                                                    |
| `TextField`       | `TextField`, `TextArea`                                    | `label` is required. `hideLabel` keeps it for screen readers. `error` marks the field as invalid.                                                                                                 |
| `Select`          | `Select`                                                   | Controlled: `options`, `value`, `onValueChange`.                                                                                                                                                  |
| `Toggles`         | `Checkbox`, `Switch`                                       | Controlled: `checked`, `onCheckedChange`.                                                                                                                                                         |
| `Tabs`            | `Tabs`                                                     | `tabs` is a list of `{ id, label, content, keepMounted? }`. It fills its parent, and each panel scrolls.                                                                                          |
| `Dialog`          | `Dialog`, `ConfirmDialog`                                  | Controlled with `open` and `onOpenChange`. `ConfirmDialog` starts on Cancel.                                                                                                                      |
| `Tooltip`         | `Tooltip`                                                  | Extra help only. Touch and screen reader users don't get it.                                                                                                                                      |
| `Menu`            | `Menu`                                                     | `trigger` is a `Button` or `IconButton`. `items` is a list of `{ id, label, onSelect }`.                                                                                                          |
| `Table`           | `Table`, `sortRows`, `Column`, `Sort`                      | A column with `sortValue` is sortable. `virtual` draws only visible rows and needs a parent with a fixed height. Define `columns` outside the component.                                          |
| `SplitPane`       | `SplitPane`                                                | Two panes, `horizontal` or `vertical`. Sizes are percentages. `storageKey` remembers the size. Nest them for three panes.                                                                         |
| `toast`           | `toast(message, kind?)`, `announce(message, urgency?)`     | `toast` shows and announces. `announce` is for screen readers only, for changes that are already visible, such as test results.                                                                   |
| `States`          | `LoadingState`, `EmptyState`, `ErrorState`, `OfflineState` | Pages usually get these from `QueryView`.                                                                                                                                                         |
| `Markdown`        | `Markdown`, `MarkdownHighlight`                            | See below.                                                                                                                                                                                        |
| `CodeBlock`       | `CodeBlock`                                                | Read-only code. Colors load on demand for Python, Java, C++, JavaScript and TypeScript.                                                                                                           |
| `DescriptionList` | `DescriptionList`                                          | Names and values in two columns.                                                                                                                                                                  |
| `codemirror`      | `editorTheme`                                              | A CodeMirror extension. Import it only from code that is loaded on demand.                                                                                                                        |

### Markdown

Use it for all text from lessons, problems and the tutor. It never sets HTML. Raw HTML shows as text, remote images become links, and external links are marked.

- `variant="prose"` is for lessons. `compact`, the default, is for everything else.
- `minHeadingLevel` lowers headings to fit the page. It is 2 by default, so text can never add a second `h1`.
- `headingIds` adds IDs such as `common-mistakes` and scrolls to the one in the URL. Use it for one text per page.
- `highlights` marks spans of the source. Pass the `start` and `end` of a `Highlight` from the API with an `id` that you choose. `onHighlightSelect(id)` makes the marks into buttons, and `activeHighlight` shows which one is open. To scroll to a mark, find `[data-highlight-id="..."]`.
- Keep `highlights` and `onHighlightSelect` stable between renders.

In the editor, give decorations the same look with `Decoration.mark({ class: "tutor-mark", attributes: { "data-category": "mistake" } })`.

## Shell

Pages are in `src/features`, and [`../shell/routes.tsx`](../shell/routes.tsx) loads each one on demand from its `index.tsx` default export.

| File in `src/shell` | Exports                                       | Notes                                                                                                                                                                    |
| ------------------- | --------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `Page`              | `Page`                                        | Every page renders it. `title` sets the `h1` and the browser title. `layout="fill"` gives the page a fixed height for `SplitPane` and virtual tables.                    |
| `api`               | `unwrap`, `ApiError`, `UnreachableError`      | `queryFn: ({ signal }) => unwrap(api.GET("/lessons", { signal }))`                                                                                                       |
| `QueryView`         | `QueryView`                                   | Shows the loading, error and offline states of a query.                                                                                                                  |
| `tutor`             | `useTutorSlot()`, `useTutorPage(page)`        | `useTutorSlot` gives the tutor panel its `page`, `isOpen` and `setOpen`. The problem page calls `useTutorPage` with `getCode`, and rapid fire calls it with the item ID. |
| `format`            | `labelOf`, `difficultyRank`, `formatDateTime` |                                                                                                                                                                          |

The shell provides the "Tutor" heading, the close button and the scrolling area. `features/tutor` provides the content, and can use `h-full` to pin its message box to the bottom.

Read URL parameters with `getRouteApi("/problems/$slug").useParams()`. The filters of the problem list are in the `ProblemSearch` type.

## Checks

- `npm test` checks behavior, Markdown safety and the contrast of every token pair.
- `npm run test:e2e` opens every page in Chromium at 1440px and 1024px, runs axe, uses the keyboard, fails on console messages and saves screenshots to `test-results/design-system/`. Run `npx playwright install chromium` once first.
