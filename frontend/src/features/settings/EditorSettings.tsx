import type { Schemas } from "../../api/client";
import { Select } from "../../design/Select";
import { Switch } from "../../design/Toggles";
import { LANGUAGE_OPTIONS } from "../coding/languages";
import type { SettingsChange } from "./useSaveSettings";

const FONT_SIZES = [10, 12, 13, 14, 15, 16, 18, 20, 24, 28];

/** Adds a saved value that the list doesn't have. */
export const withValue = (list: readonly number[], value: number) =>
  list.includes(value) ? list : [...list, value].sort((a, b) => a - b);

/** Settings of the code editor. */
export function EditorSettings({
  settings,
  onChange,
}: {
  settings: Schemas["Settings"];
  onChange: (change: SettingsChange) => void;
}) {
  return (
    <section aria-labelledby="editor" className="flex flex-col gap-4">
      <h2 id="editor" className="text-lg font-semibold">
        Editor
      </h2>
      <div className="w-60">
        <Select
          label="Default language"
          options={LANGUAGE_OPTIONS}
          value={settings.default_language}
          onValueChange={(default_language) => {
            onChange({ default_language });
          }}
        />
      </div>
      <div className="w-60">
        <Select
          label="Font size"
          options={withValue(FONT_SIZES, settings.editor_font_size).map((size) => ({
            value: String(size),
            label: `${String(size)} px`,
          }))}
          value={String(settings.editor_font_size)}
          onValueChange={(size) => {
            onChange({ editor_font_size: Number(size) });
          }}
        />
      </div>
      <Switch
        label="Vim keybindings"
        checked={settings.vim_mode}
        onCheckedChange={(vim_mode) => {
          onChange({ vim_mode });
        }}
      />
      <Switch
        label="Timer"
        description="Counts up from when you open a problem."
        checked={settings.show_timer}
        onCheckedChange={(show_timer) => {
          onChange({ show_timer });
        }}
      />
    </section>
  );
}
