import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Link } from "@tanstack/react-router";
import { lazy, Suspense, useLayoutEffect, useMemo, useRef, type ReactNode } from "react";

import { api, type Schemas } from "../../../api/client";
import { Button } from "../../../design/Button";
import { CheckIcon } from "../../../design/icons";
import { Markdown } from "../../../design/Markdown";
import { LoadingState } from "../../../design/States";
import { announce, toast } from "../../../design/toast";
import { unwrap } from "../../../shell/api";
import { useSettings } from "../../coding/problem/useSettings";
import { InlineMarkdown } from "../../rapid-fire/InlineMarkdown";
import { topicLabel } from "../../rapid-fire/topics";
import { sectionName } from "../lessons";
import { outline, splitLesson, type Heading } from "./content";
import { RunnableExample } from "./RunnableExample";
import { useLessonLanguage } from "./useLessonLanguage";

const LessonFigure = lazy(() => import("../visualizations"));

const SELF_CHECK = "check-yourself";

/** The headings of a lesson, and the self-check after them. */
export function contentsOf(body: string): Heading[] {
  return [
    ...outline(body).filter(({ level }) => level <= 3),
    { id: SELF_CHECK, title: "Self-check", level: 2 },
  ];
}

/** Links to the headings. */
export function Contents({ headings }: { headings: readonly Heading[] }) {
  return (
    <ul className="flex flex-col gap-1.5">
      {headings.map(({ id, title, level }) => (
        <li key={id} className={level > 2 ? "pl-3" : undefined}>
          <a href={`#${id}`} className="text-text-secondary hover:text-text hover:underline">
            {title}
          </a>
        </li>
      ))}
    </ul>
  );
}

function Completion({ lesson }: { lesson: Schemas["Lesson"] }) {
  const client = useQueryClient();
  const { slug, completed } = lesson;
  const save = useMutation({
    mutationFn: (next: boolean) =>
      unwrap(
        api.PUT("/lessons/{slug}/completion", {
          params: { path: { slug } },
          body: { completed: next },
        }),
      ),
    onSuccess: (_, next) => {
      client.setQueryData<Schemas["Lesson"]>(
        ["lesson", slug],
        (old) => old && { ...old, completed: next },
      );
      client.setQueryData<Schemas["LessonSummary"][]>(["lessons"], (old) =>
        old?.map((item) => (item.slug === slug ? { ...item, completed: next } : item)),
      );
      announce(next ? "Marked as read." : "Marked as unread.");
      for (const queryKey of [["home"], ["progress"]]) void client.invalidateQueries({ queryKey });
    },
    onError: (error) => {
      toast(`Can't save that you read this lesson. ${error.message}`, "error");
    },
  });
  return (
    <div className="flex items-center gap-3 border-t border-border pt-4">
      <Button
        pending={save.isPending}
        onClick={() => {
          save.mutate(!completed);
        }}
      >
        {completed ? "Mark as unread" : "Mark as read"}
      </Button>
      {completed && (
        <p className="flex items-center gap-1.5 text-text-secondary">
          <CheckIcon className="size-4 text-success" />
          You have read this lesson
        </p>
      )}
    </div>
  );
}

function Related({ heading, children }: { heading: string; children: ReactNode }) {
  return (
    <section>
      <h3 className="font-semibold">{heading}</h3>
      <ul className="mt-1 flex flex-col gap-1">{children}</ul>
    </section>
  );
}

function Neighbor({ link, label }: { link: Schemas["Link"]; label: string }) {
  return (
    <Link
      to="/learn/$slug"
      params={{ slug: link.slug }}
      className="group flex max-w-full flex-col rounded-sm py-1"
    >
      <span className="text-sm text-text-secondary">{label}</span>
      <span className="link">{link.title}</span>
    </Link>
  );
}

/** The lesson itself: text, figure, examples, self-check and links. */
export function LessonContent({
  lesson,
  headings,
}: {
  lesson: Schemas["Lesson"];
  headings: readonly Heading[];
}) {
  const { body, visualization } = lesson;
  const [settings] = useSettings();
  const [language, setLanguage] = useLessonLanguage(settings.default_language);
  const segments = useMemo(
    () => splitLesson(body, visualization !== undefined),
    [body, visualization],
  );

  // Every piece of text numbers its repeated headings on its own. The IDs must count through the whole lesson, because
  // search results use them.
  const text = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    const all = outline(body);
    const elements = text.current?.querySelectorAll<HTMLElement>(
      ".markdown :is(h2, h3, h4, h5, h6)",
    );
    if (elements?.length !== all.length) return;
    all.forEach(({ id }, index) => {
      const element = elements[index];
      if (element) element.id = id;
    });
  }, [body]);

  const links = [lesson.related_lessons, lesson.related_problems, lesson.rapid_fire_topics];
  return (
    <>
      <p className="-mt-3 text-text-secondary">
        {sectionName(lesson.section)}, about {lesson.minutes} min
      </p>
      <details className="rounded-sm border border-border px-3 py-2 @6xl:hidden">
        <summary className="cursor-pointer">On this page</summary>
        <nav aria-label="On this page" className="pt-2">
          <Contents headings={headings} />
        </nav>
      </details>
      <div ref={text} className="flex flex-col gap-5">
        {segments.map((segment, index) => {
          if (segment.kind === "text")
            return (
              <Markdown key={index} variant="prose" headingIds>
                {segment.markdown}
              </Markdown>
            );
          if (segment.kind === "example")
            return (
              <RunnableExample
                key={index}
                code={segment.code}
                language={language}
                onLanguageChange={setLanguage}
              />
            );
          return (
            visualization !== undefined && (
              <Suspense key={index} fallback={<LoadingState label="Loading the figure" />}>
                <LessonFigure slug={visualization} />
              </Suspense>
            )
          );
        })}
      </div>
      <section aria-labelledby={SELF_CHECK} className="mt-4">
        <h2 id={SELF_CHECK} className="scroll-mt-4 text-xl font-semibold">
          Self-check
        </h2>
        <p className="mt-1 text-text-secondary">Answer in your own words first.</p>
        {lesson.self_check.map((item) => (
          <details key={item.question} className="border-b border-border py-3">
            <summary className="cursor-pointer">
              <InlineMarkdown>{item.question}</InlineMarkdown>
            </summary>
            <div className="mt-2 pl-4 text-text-secondary">
              <Markdown>{item.answer}</Markdown>
            </div>
          </details>
        ))}
      </section>
      {links.some((list) => list.length > 0) && (
        <section aria-labelledby="keep-going" className="mt-4 flex flex-col gap-4">
          <h2 id="keep-going" className="text-xl font-semibold">
            Keep going
          </h2>
          {lesson.related_problems.length > 0 && (
            <Related heading="Practice problems">
              {lesson.related_problems.map(({ slug, title }) => (
                <li key={slug}>
                  <Link to="/problems/$slug" params={{ slug }} className="link">
                    {title}
                  </Link>
                </li>
              ))}
            </Related>
          )}
          {lesson.rapid_fire_topics.length > 0 && (
            <Related heading="Rapid fire questions">
              {lesson.rapid_fire_topics.map((topic) => (
                <li key={topic}>
                  <Link to="/rapid-fire" hash={topic} className="link">
                    {topicLabel(topic)}
                  </Link>
                </li>
              ))}
            </Related>
          )}
          {lesson.related_lessons.length > 0 && (
            <Related heading="Related lessons">
              {lesson.related_lessons.map(({ slug, title }) => (
                <li key={slug}>
                  <Link to="/learn/$slug" params={{ slug }} className="link">
                    {title}
                  </Link>
                </li>
              ))}
            </Related>
          )}
        </section>
      )}
      <Completion lesson={lesson} />
      {(lesson.previous ?? lesson.next) && (
        <nav aria-label="Previous and next lesson" className="grid grid-cols-2 gap-4 pb-4">
          <div>{lesson.previous && <Neighbor link={lesson.previous} label="Previous" />}</div>
          <div className="text-right [&>a]:items-end">
            {lesson.next && <Neighbor link={lesson.next} label="Next" />}
          </div>
        </nav>
      )}
    </>
  );
}
