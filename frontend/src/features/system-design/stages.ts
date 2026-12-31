import type { Schemas } from "../../api/client";

export type Notes = Schemas["DesignStages"];
export type StageId = keyof Notes;

/** The steps of a design interview, in order. */
export const STAGES: readonly { id: StageId; name: string }[] = [
  { id: "requirements", name: "Requirements" },
  { id: "estimates", name: "Estimates" },
  { id: "api", name: "API" },
  { id: "data_model", name: "Data model" },
  { id: "high_level", name: "High-level design" },
  { id: "deep_dives", name: "Deep dives" },
  { id: "trade_offs", name: "Trade-offs" },
];

export const EMPTY_NOTES: Notes = {
  requirements: "",
  estimates: "",
  api: "",
  data_model: "",
  high_level: "",
  deep_dives: "",
  trade_offs: "",
};
