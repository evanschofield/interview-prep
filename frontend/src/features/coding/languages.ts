import type { Schemas } from "../../api/client";

type Language = Schemas["Language"];

/** Display names, in the order of the language selector. */
export const LANGUAGE_NAMES: Record<Language, string> = {
  python: "Python",
  java: "Java",
  cpp: "C++",
  javascript: "JavaScript",
  typescript: "TypeScript",
};

const LANGUAGES = Object.keys(LANGUAGE_NAMES) as Language[];

/** Options for a `Select`. */
export const LANGUAGE_OPTIONS = LANGUAGES.map((value) => ({ value, label: LANGUAGE_NAMES[value] }));

const key = (slug: string) => `coding-language:${slug}`;

/** The language that the user last chose for a problem, or else the default from Settings. */
export function readLanguage(slug: string, fallback: Language): Language {
  const stored = localStorage.getItem(key(slug));
  return LANGUAGES.find((language) => language === stored) ?? fallback;
}

export function rememberLanguage(slug: string, language: Language): void {
  localStorage.setItem(key(slug), language);
}
