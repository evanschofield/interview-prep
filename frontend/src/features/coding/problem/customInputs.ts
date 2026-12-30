import type { Schemas } from "../../../api/client";

type Params = Schemas["Problem"]["params"];

/** The text of one custom input, with one value for each parameter. */
export interface CustomInput {
  id: number;
  values: readonly string[];
}

/** As many as the API accepts. */
export const MAX_CUSTOM_INPUTS = 10;

/** Class-design problems have no parameters. Their input is one list of calls. */
export function fieldsFor(params: Params): { label: string; error: string }[] {
  if (params.length === 0) return [{ label: "Calls", error: "Enter the calls as JSON." }];
  return params.map(({ name, type_label }) => ({
    label: `${name} (${type_label})`,
    error: /string/i.test(type_label)
      ? "Enter a JSON value. Text needs double quotes."
      : "Enter a JSON value, such as 3 or [1, 2].",
  }));
}

/** Whether a value is JSON. */
export function isValid(value: string): boolean {
  try {
    JSON.parse(value);
    return true;
  } catch {
    return false;
  }
}

/**
 * Builds the JSON text that the API takes. It joins the user's own text instead of parsing it,
 * because JavaScript would round 64-bit integers.
 */
export function toRequest(input: CustomInput, params: Params): string {
  return params.length === 0 ? (input.values[0] ?? "") : `[${input.values.join(", ")}]`;
}
