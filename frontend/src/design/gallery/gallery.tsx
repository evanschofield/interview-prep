// Every component in one page, for development and automated checks. The build doesn't include it.
// Start `npm run dev:mock` and open /src/design/gallery/index.html.
import "../../styles.css";

import { LRLanguage } from "@codemirror/language";
import { EditorState } from "@codemirror/state";
import {
  EditorView,
  highlightActiveLine,
  highlightActiveLineGutter,
  lineNumbers,
} from "@codemirror/view";
import { parser } from "@lezer/python";
import { StrictMode, useEffect, useRef, useState, type ReactNode } from "react";
import { createRoot } from "react-dom/client";

import { Button, IconButton } from "../Button";
import { CodeBlock } from "../CodeBlock";
import { editorTheme } from "../codemirror";
import { DescriptionList } from "../DescriptionList";
import { ConfirmDialog, Dialog } from "../Dialog";
import { CloseIcon } from "../icons";
import { Markdown } from "../Markdown";
import { Menu } from "../Menu";
import { Notifications } from "../Notifications";
import { Select } from "../Select";
import { SplitPane } from "../SplitPane";
import { EmptyState, ErrorState, OfflineState } from "../States";
import { Table, type Column } from "../Table";
import { Tabs } from "../Tabs";
import { TextArea, TextField } from "../TextField";
import { announce, toast } from "../toast";
import { Checkbox, Switch } from "../Toggles";

const CODE = `class Solution:
    def shortest_return(self, plates: list[str]) -> int:
        # Remember where each plate was last seen.
        last_seen: dict[str, int] = {}
        best = -1
        for i, plate in enumerate(plates):
            if plate in last_seen:
                best = min(best, i - last_seen[plate])
            last_seen[plate] = i
        return best
`;

const MARKDOWN = `# A heading that must not be an h1

A paragraph with **strong**, *emphasis*, \`code\`, an [internal link](/learn) and an [external one](https://example.com).
Return the *smallest* return distance. If no plate appears twice, return \`-1\`.

<script>alert("raw HTML")</script>

![A remote picture](https://example.com/picture.png)

> A quote.

1. First
2. Second
   - Nested

| Operation | Average |
|---|---|
| Find | O(1) |

\`\`\`python
print("highlighted", 42)  # comment
\`\`\`
`;
const span = (id: string, quote: string, category: "clue" | "mistake" | "consider") => ({
  id,
  start: MARKDOWN.indexOf(quote),
  end: MARKDOWN.indexOf(quote) + quote.length,
  category,
});
const HIGHLIGHTS = [
  span("a", "the *smallest* return distance", "clue"),
  span("b", "return `-1`", "mistake"),
  span("c", "A quote", "consider"),
];

interface Row {
  id: number;
  title: string;
  score: number;
}
const ROWS: Row[] = Array.from({ length: 1200 }, (_, i) => ({
  id: i,
  title: `Problem ${String(i + 1)}`,
  score: (i * 7919) % 1000,
}));
const COLUMNS: Column<Row>[] = [
  {
    id: "title",
    header: "Title",
    cell: (row) => (
      <a className="text-accent" href="#table">
        {row.title}
      </a>
    ),
    sortValue: (row) => row.title,
  },
  {
    id: "score",
    header: "Score",
    cell: (row) => row.score,
    sortValue: (row) => row.score,
    align: "right",
    width: "8rem",
  },
];

function Editor() {
  const host = useRef<HTMLDivElement>(null);
  useEffect(() => {
    if (!host.current) return;
    const view = new EditorView({
      parent: host.current,
      state: EditorState.create({
        doc: CODE,
        extensions: [
          lineNumbers(),
          highlightActiveLine(),
          highlightActiveLineGutter(),
          LRLanguage.define({ parser }),
          EditorView.contentAttributes.of({ "aria-label": "Code" }),
          editorTheme,
        ],
      }),
    });
    return () => {
      view.destroy();
    };
  }, []);
  return <div ref={host} className="h-full" />;
}

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <section className="flex flex-col gap-3 border-t border-border pt-4">
      <h2 className="text-lg font-semibold">{title}</h2>
      {children}
    </section>
  );
}

function Gallery() {
  const [language, setLanguage] = useState("python");
  const [checked, setChecked] = useState(true);
  const [on, setOn] = useState(false);
  const [dialog, setDialog] = useState(false);
  const [confirm, setConfirm] = useState(false);
  const [active, setActive] = useState<string>();
  const nothing = () => undefined;

  return (
    <main className="mx-auto flex max-w-280 flex-col gap-6 p-6">
      <h1 className="text-xl font-semibold">Component gallery</h1>
      <Section title="Buttons">
        <div className="flex flex-wrap items-center gap-2">
          <Button variant="primary" shortcut="Mod+Enter">
            Submit
          </Button>
          <Button shortcut="Mod+'">Run</Button>
          <Button variant="quiet">Quiet</Button>
          <Button variant="danger">Erase all data</Button>
          <Button disabled>Disabled</Button>
          <Button pending>Running</Button>
          <IconButton label="Close" icon={<CloseIcon />} />
          <Menu
            trigger={<Button>More</Button>}
            items={[
              {
                id: "reset",
                label: "Reset to starter code",
                onSelect: () => {
                  announce("Code reset");
                },
              },
              { id: "clear", label: "Clear conversation", danger: true, onSelect: nothing },
            ]}
          />
        </div>
      </Section>
      <Section title="Fields">
        <div className="grid grid-cols-2 gap-4">
          <TextField
            label="Server"
            description="A server on this computer."
            defaultValue="http://127.0.0.1:1234"
          />
          <TextField label="Font size" error="Enter a number from 10 to 28." defaultValue="99" />
          <Select
            label="Language"
            value={language}
            onValueChange={setLanguage}
            options={[
              { value: "python", label: "Python" },
              { value: "java", label: "Java" },
              { value: "cpp", label: "C++" },
            ]}
          />
          <TextArea label="Notes" placeholder="What must the service do?" />
          <Checkbox label="Due only" checked={checked} onCheckedChange={setChecked} />
          <Switch
            label="Vim keybindings"
            description="Applies to the code editor."
            checked={on}
            onCheckedChange={setOn}
          />
        </div>
      </Section>
      <Section title="Dialogs and messages">
        <div className="flex gap-2">
          <Button
            onClick={() => {
              setDialog(true);
            }}
          >
            Open dialog
          </Button>
          <Button
            onClick={() => {
              setConfirm(true);
            }}
          >
            View solutions
          </Button>
          <Button
            onClick={() => {
              toast("Settings saved", "success");
            }}
          >
            Show toast
          </Button>
          <Button
            onClick={() => {
              toast("Can't save the draft", "error");
            }}
          >
            Show error toast
          </Button>
        </div>
        <Dialog
          open={dialog}
          onOpenChange={setDialog}
          title="Import data"
          description="This replaces your progress."
          footer={<Button variant="primary">Import</Button>}
        >
          <TextField label="File name" />
        </Dialog>
        <ConfirmDialog
          open={confirm}
          onOpenChange={setConfirm}
          title="View solutions?"
          description="Working it out first is better practice."
          confirmLabel="View solutions"
          onConfirm={() => {
            toast("Solutions shown");
          }}
        />
      </Section>
      <Section title="Split panes, tabs and editor">
        <div className="h-96 border border-border">
          <SplitPane
            label="Resize statement and editor"
            defaultSize={40}
            first={
              <Tabs
                label="Problem"
                tabs={[
                  {
                    id: "description",
                    label: "Description",
                    content: (
                      <div className="p-4">
                        <Markdown>{"Return the *smallest* distance."}</Markdown>
                      </div>
                    ),
                  },
                  {
                    id: "submissions",
                    label: "Submissions",
                    content: <p className="p-4">1 submission</p>,
                  },
                ]}
              />
            }
            second={
              <SplitPane
                direction="vertical"
                label="Resize editor and results"
                defaultSize={65}
                first={<Editor />}
                second={<p className="p-4">3 of 15 tests failed</p>}
              />
            }
          />
        </div>
      </Section>
      <Section title="Table">
        <div id="table" className="h-72">
          <Table
            label="Scores"
            virtual
            columns={COLUMNS}
            rows={ROWS}
            rowKey={(row) => row.id}
            defaultSort={{ column: "title", direction: "ascending" }}
          />
        </div>
      </Section>
      <Section title="Markdown">
        <Markdown highlights={HIGHLIGHTS} activeHighlight={active} onHighlightSelect={setActive}>
          {MARKDOWN}
        </Markdown>
      </Section>
      <Section title="Code block">
        <CodeBlock language="python" code={CODE} />
      </Section>
      <Section title="States">
        <EmptyState
          title="No problems match these filters."
          action={<Button>Clear filters</Button>}
        />
        <ErrorState
          title="Can't open this problem"
          message="No problem has that name."
          onRetry={nothing}
        />
        <OfflineState onRetry={nothing} />
        <DescriptionList
          items={[
            ["Version", "0.1.0"],
            ["Code sandbox", "Ready"],
          ]}
        />
      </Section>
      <Notifications />
    </main>
  );
}

const root = document.getElementById("root");
if (root)
  createRoot(root).render(
    <StrictMode>
      <Gallery />
    </StrictMode>,
  );
