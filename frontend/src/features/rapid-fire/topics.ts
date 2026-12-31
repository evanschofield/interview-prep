import { labelOf } from "../../shell/format";

/** The name of a rapid fire topic, such as "API design" for `api-design`. */
export function topicLabel(topic: string): string {
  return labelOf(topic).replace(/^(Api|Sql)\b/, (word) => word.toUpperCase());
}
