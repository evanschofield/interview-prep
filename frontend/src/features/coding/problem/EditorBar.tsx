import { useState } from "react";

import type { Schemas } from "../../../api/client";
import { IconButton } from "../../../design/Button";
import { ConfirmDialog, Dialog } from "../../../design/Dialog";
import { SettingsIcon } from "../../../design/icons";
import { Menu } from "../../../design/Menu";
import { Select } from "../../../design/Select";
import { Switch } from "../../../design/Toggles";
import { LANGUAGE_NAMES, LANGUAGE_OPTIONS } from "../languages";
import type { SaveState } from "./drafts";
import { Timer } from "./Timer";
import type { EditorSettings } from "./useSettings";

const FONT_SIZES = [10, 12, 13, 14, 15, 16, 18, 20, 24, 28];

const SAVE_TEXT: Record<SaveState["status"], string> = {
  idle: "",
  saving: "Saving",
  saved: "Saved",
  failed: "Not saved",
};

/** The row above the editor: language, save state, timer and options. */
export function EditorBar({
  language,
  onLanguageChange,
  saveStatus,
  settings,
  onSettingsChange,
  onFind,
  onReset,
}: {
  language: Schemas["Language"];
  onLanguageChange: (language: Schemas["Language"]) => void;
  saveStatus: SaveState["status"];
  settings: EditorSettings;
  onSettingsChange: (change: Partial<EditorSettings>) => void;
  onFind: () => void;
  onReset: () => void;
}) {
  const [dialog, setDialog] = useState<"settings" | "reset">();
  const onOpenChange = (open: boolean) => {
    if (!open) setDialog(undefined);
  };
  const size = settings.editor_font_size;
  const sizes = FONT_SIZES.includes(size)
    ? FONT_SIZES
    : [...FONT_SIZES, size].sort((a, b) => a - b);
  return (
    <div className="flex shrink-0 items-center gap-2 border-b border-border px-2 py-1">
      <div className="w-34">
        <Select
          label="Language"
          hideLabel
          options={LANGUAGE_OPTIONS}
          value={language}
          onValueChange={onLanguageChange}
        />
      </div>
      <p className="text-sm text-text-secondary">{SAVE_TEXT[saveStatus]}</p>
      <div className="ml-auto flex items-center gap-1">
        {settings.show_timer && <Timer />}
        <Menu
          trigger={<IconButton label="Editor options" icon={<SettingsIcon />} />}
          items={[
            { id: "find", label: "Find and replace", onSelect: onFind },
            {
              id: "settings",
              label: "Editor settings",
              onSelect: () => {
                setDialog("settings");
              },
            },
            {
              id: "reset",
              label: "Reset to starter code",
              danger: true,
              onSelect: () => {
                setDialog("reset");
              },
            },
          ]}
        />
      </div>
      <Dialog
        open={dialog === "settings"}
        onOpenChange={onOpenChange}
        title="Editor settings"
        description="These apply to every problem."
      >
        <div className="flex flex-col gap-4">
          <div className="w-40">
            <Select
              label="Font size"
              options={sizes.map((value) => ({
                value: String(value),
                label: `${String(value)} px`,
              }))}
              value={String(size)}
              onValueChange={(value) => {
                onSettingsChange({ editor_font_size: Number(value) });
              }}
            />
          </div>
          <Switch
            label="Vim keybindings"
            checked={settings.vim_mode}
            onCheckedChange={(vim_mode) => {
              onSettingsChange({ vim_mode });
            }}
          />
          <Switch
            label="Timer"
            description="Counts up from when you open a problem."
            checked={settings.show_timer}
            onCheckedChange={(show_timer) => {
              onSettingsChange({ show_timer });
            }}
          />
        </div>
      </Dialog>
      <ConfirmDialog
        open={dialog === "reset"}
        onOpenChange={onOpenChange}
        title="Reset to starter code?"
        description={`This replaces your ${LANGUAGE_NAMES[language]} code for this problem. Undo in the editor brings it back until you leave the page.`}
        confirmLabel="Reset code"
        danger
        onConfirm={onReset}
      />
    </div>
  );
}
