import { EditorState } from "@codemirror/state";
import { EditorView } from "@codemirror/view";
import { act, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { expect, test, vi } from "vitest";

import { Button } from "./Button";
import { editorTheme } from "./codemirror";
import { ConfirmDialog } from "./Dialog";
import { Notifications } from "./Notifications";
import { Select } from "./Select";
import { useShortcut } from "./shortcuts";
import { SplitPane } from "./SplitPane";
import { sortRows, Table, type Column } from "./Table";
import { Tabs } from "./Tabs";
import { TextArea, TextField } from "./TextField";
import { announce, toast } from "./toast";
import { Switch } from "./Toggles";

interface Row {
  name: string;
  size?: number;
}
const COLUMNS: Column<Row>[] = [
  { id: "name", header: "Name", cell: (row) => row.name, sortValue: (row) => row.name },
  { id: "size", header: "Size", cell: (row) => row.size, sortValue: (row) => row.size },
];
const ROWS: Row[] = [{ name: "b10", size: 2 }, { name: "b9" }, { name: "a", size: 1 }];
const names = (rows: readonly Row[]) => rows.map((row) => row.name);

test("sorts text naturally and keeps missing values last in both directions", () => {
  expect(names(sortRows(ROWS, COLUMNS, { column: "name", direction: "ascending" }))).toEqual([
    "a",
    "b9",
    "b10",
  ]);
  for (const [direction, expected] of [
    ["ascending", ["a", "b10", "b9"]],
    ["descending", ["b10", "a", "b9"]],
  ] as const)
    expect(names(sortRows(ROWS, COLUMNS, { column: "size", direction }))).toEqual(expected);
});

test("table headers sort with the keyboard and say so", async () => {
  render(<Table label="Files" columns={COLUMNS} rows={ROWS} rowKey={(row) => row.name} />);
  screen.getByRole("button", { name: "Name" }).focus();
  await userEvent.keyboard("{Enter}{Enter}");
  expect(screen.getByRole("columnheader", { name: "Name" })).toHaveAttribute(
    "aria-sort",
    "descending",
  );
  expect(within(screen.getAllByRole("row")[1] as HTMLElement).getByText("b10")).toBeVisible();
});

test("a virtual table keeps the document small and reports its full size", () => {
  const rows = Array.from({ length: 1200 }, (_, i) => ({ name: String(i) }));
  render(<Table label="Files" virtual columns={COLUMNS} rows={rows} rowKey={(row) => row.name} />);
  expect(screen.getByRole("table")).toHaveAttribute("aria-rowcount", "1201");
  expect(screen.getAllByRole("row").length).toBeLessThan(50);
});

test("split panes respect their limits and remember their size", async () => {
  const pane = (
    <SplitPane label="Resize" first="a" second="b" min={30} max={60} storageKey="test" />
  );
  const { unmount } = render(pane);
  const divider = screen.getByRole("separator", { name: "Resize" });
  divider.focus();
  await userEvent.keyboard("{ArrowLeft}");
  expect(divider).toHaveAttribute("aria-valuenow", "48");
  await userEvent.keyboard("{End}{ArrowRight}");
  expect(divider).toHaveAttribute("aria-valuenow", "60");
  unmount();
  render(pane);
  expect(screen.getByRole("separator")).toHaveAttribute("aria-valuenow", "60");
  localStorage.clear();
});

test("a confirm dialog starts on Cancel and confirms only when asked", async () => {
  const onConfirm = vi.fn();
  function Example() {
    const [open, setOpen] = useState(false);
    return (
      <>
        <Button
          onClick={() => {
            setOpen(true);
          }}
        >
          Reset
        </Button>
        <ConfirmDialog
          open={open}
          onOpenChange={setOpen}
          title="Reset to starter code?"
          description="This deletes your code."
          confirmLabel="Reset code"
          onConfirm={onConfirm}
        />
      </>
    );
  }
  render(<Example />);
  await userEvent.click(screen.getByRole("button", { name: "Reset" }));
  const dialog = await screen.findByRole("alertdialog", { name: "Reset to starter code?" });
  await vi.waitFor(() => {
    expect(within(dialog).getByRole("button", { name: "Cancel" })).toHaveFocus();
  });
  await userEvent.keyboard("{Enter}");
  expect(onConfirm).not.toHaveBeenCalled();
  await userEvent.click(screen.getByRole("button", { name: "Reset" }));
  await userEvent.click(await screen.findByRole("button", { name: "Reset code" }));
  expect(onConfirm).toHaveBeenCalledOnce();
});

test("a pending button ignores presses and keeps focus", async () => {
  const onClick = vi.fn();
  render(
    <Button pending onClick={onClick}>
      Running
    </Button>,
  );
  await userEvent.tab();
  expect(screen.getByRole("button")).toHaveFocus();
  await userEvent.keyboard("{Enter}");
  expect(onClick).not.toHaveBeenCalled();
});

test("shortcuts need exactly their modifiers and win over the focused field", async () => {
  const onSubmit = vi.fn();
  const onKeyDown = vi.fn();
  function Example() {
    useShortcut("Mod+Enter", onSubmit);
    return <input onKeyDown={onKeyDown} />;
  }
  render(<Example />);
  await userEvent.click(screen.getByRole("textbox"));
  await userEvent.keyboard("{Enter}{Control>}{Shift>}{Enter}{/Shift}{/Control}");
  expect(onSubmit).not.toHaveBeenCalled();
  onKeyDown.mockClear();
  await userEvent.keyboard("{Control>}{Enter}{/Control}");
  expect(onSubmit).toHaveBeenCalledOnce();
  expect(onKeyDown).toHaveBeenCalledOnce(); // Only the Control key itself.
});

test("fields connect their label, description and error", async () => {
  const onValueChange = vi.fn();
  render(
    <>
      <TextField
        label="Font size"
        description="In pixels."
        error="Enter a number."
        onValueChange={onValueChange}
      />
      <TextArea label="Notes" defaultValue="Draft" />
    </>,
  );
  const input = screen.getByRole("textbox", { name: "Font size" });
  expect(input).toBeInvalid();
  expect(input).toHaveAccessibleDescription(/In pixels\..*Enter a number\./);
  await userEvent.type(input, "7");
  expect(onValueChange).toHaveBeenCalledWith("7");
  expect(screen.getByRole("textbox", { name: "Notes" })).toHaveValue("Draft");
});

test("select, switch and tabs work with the keyboard", async () => {
  const onSelect = vi.fn();
  const onSwitch = vi.fn();
  render(
    <>
      <Select
        label="Language"
        value="python"
        onValueChange={onSelect}
        options={[
          { value: "python", label: "Python" },
          { value: "java", label: "Java" },
        ]}
      />
      <Switch label="Vim keybindings" checked={false} onCheckedChange={onSwitch} />
      <Tabs
        label="Problem"
        tabs={[
          { id: "a", label: "Description", content: "Statement" },
          { id: "b", label: "Submissions", content: "None yet" },
        ]}
      />
    </>,
  );
  await userEvent.tab();
  expect(screen.getByRole("combobox", { name: "Language" })).toHaveFocus();
  await userEvent.keyboard("{Enter}");
  await screen.findByRole("option", { name: "Java" });
  await userEvent.keyboard("{ArrowDown}{Enter}");
  expect(onSelect).toHaveBeenCalledWith("java");

  screen.getByRole("switch", { name: "Vim keybindings" }).focus();
  await userEvent.keyboard(" ");
  expect(onSwitch).toHaveBeenCalledWith(true);

  screen.getByRole("tab", { name: "Description" }).focus();
  await userEvent.keyboard("{ArrowRight}");
  expect(await screen.findByRole("tabpanel", { name: "Submissions" })).toHaveTextContent(
    "None yet",
  );
});

test("announcements and toasts reach live regions", async () => {
  render(<Notifications />);
  announce("3 of 15 tests failed");
  const message = await screen.findByText("3 of 15 tests failed");
  expect(message).toHaveAttribute("aria-live", "polite");
  act(() => {
    toast("Can't save the draft", "error");
  });
  expect((await screen.findByText("Can't save the draft")).closest("[aria-live]")).not.toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Dismiss" }));
  await vi.waitFor(() => {
    expect(screen.queryByText("Can't save the draft")).toBeNull();
  });
});

test("the editor theme loads", () => {
  const view = new EditorView({
    parent: document.body,
    state: EditorState.create({ doc: "x = 1", extensions: editorTheme }),
  });
  expect(view.state.facet(EditorView.darkTheme)).toBe(true);
  view.destroy();
});
