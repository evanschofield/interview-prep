import { useQuery } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { useEffect, useRef } from "react";

import { CheckIcon } from "../../../design/icons";
import { bySection, lessonsQuery, sectionName } from "../lessons";

/** Every lesson by section, next to the open one. It stays in place while the user moves through lessons. */
export function Sidebar({ current }: { current: string }) {
  const lessons = useQuery(lessonsQuery);
  const nav = useRef<HTMLElement>(null);
  const ready = lessons.data !== undefined;

  // Brings the open lesson into view in the list, without moving the page.
  useEffect(() => {
    const link = nav.current?.querySelector<HTMLElement>("[aria-current=page]");
    if (!nav.current || !link) return;
    const { top, bottom } = nav.current.getBoundingClientRect();
    const box = link.getBoundingClientRect();
    if (box.top < top || box.bottom > bottom) nav.current.scrollTop += box.top - (top + bottom) / 2;
  }, [current, ready]);

  return (
    <nav
      ref={nav}
      aria-label="Lessons"
      className="sticky top-0 hidden h-[calc(100dvh-3rem)] w-60 shrink-0 overflow-y-auto border-r border-border py-4 pr-2 pl-3 @3xl:block"
    >
      {bySection(lessons.data ?? []).map(([section, items]) => (
        <section key={section} className="mb-4">
          <h2 className="px-2 pb-1 text-sm font-semibold">{sectionName(section)}</h2>
          <ul>
            {items.map((lesson) => (
              <li key={lesson.slug}>
                <Link
                  to="/learn/$slug"
                  params={{ slug: lesson.slug }}
                  className="flex items-start gap-2 rounded-sm px-2 py-1 text-text-secondary -outline-offset-2 hover:bg-raised hover:text-text aria-[current=page]:bg-selected aria-[current=page]:text-text"
                >
                  <span className="flex-1">{lesson.title}</span>
                  {lesson.completed && (
                    <>
                      <CheckIcon className="mt-1 size-3.5 text-success" />
                      <span className="sr-only">, read</span>
                    </>
                  )}
                </Link>
              </li>
            ))}
          </ul>
        </section>
      ))}
    </nav>
  );
}
