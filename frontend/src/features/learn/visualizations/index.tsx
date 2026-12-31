import { findVisualization } from "./catalog";
import Player from "./Player";

/** The figure of a lesson. A slug that this version doesn't know shows nothing, so newer content can't break the page. */
export default function LessonFigure({ slug }: { slug: string }) {
  const visualization = findVisualization(slug);
  return visualization ? <Player visualization={visualization} /> : null;
}
