import { useState } from "react";

import type { Schemas } from "../../../api/client";
import { LANGUAGE_NAMES } from "../../coding/languages";
import type { ExampleCode } from "./content";

type Language = Schemas["Language"];

const KEY = "lesson-language";

/** The language of all examples. It starts as the default from Settings until the user picks another one in a lesson. */
export function useLessonLanguage(fallback: Language): [Language, (language: Language) => void] {
  const [chosen, setChosen] = useState(() => localStorage.getItem(KEY));
  const known = (Object.keys(LANGUAGE_NAMES) as Language[]).find((name) => name === chosen);
  return [
    known ?? fallback,
    (language) => {
      localStorage.setItem(KEY, language);
      setChosen(language);
    },
  ];
}

/** The tab to show. Lessons rarely have JavaScript, and then TypeScript is the closest. */
export function availableLanguage(code: ExampleCode, wanted: Language): Language {
  const languages = Object.keys(code) as Language[];
  if (languages.includes(wanted)) return wanted;
  const closest = wanted === "javascript" ? "typescript" : "javascript";
  if (wanted.endsWith("script") && languages.includes(closest)) return closest;
  return languages[0] ?? "python";
}
