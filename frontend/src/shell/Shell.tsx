import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, Outlet, useRouterState } from "@tanstack/react-router";
import {
  lazy,
  Suspense,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
  type ReactNode,
} from "react";

import { Button, IconButton } from "../design/Button";
import { cx } from "../design/cx";
import {
  CloseIcon,
  InfoIcon,
  PanelIcon,
  SearchIcon,
  SettingsIcon,
  WarningIcon,
} from "../design/icons";
import { announce } from "../design/toast";
import { Notifications } from "../design/Notifications";
import { Shortcut, useShortcut } from "../design/shortcuts";
import { LoadingState } from "../design/States";
import { Tooltip } from "../design/Tooltip";
import { healthQuery, isDown } from "./api";
import { NAV } from "./nav";
import { useProductName } from "./Page";
import { TutorSlotContext, type TutorPage } from "./tutor";

const SearchDialog = lazy(() => import("./SearchDialog"));
const NavMenu = lazy(() => import("./NavMenu"));
const TutorPanel = lazy(() => import("../features/tutor"));
const AskAboutSelection = lazy(() => import("../features/tutor/AskAboutSelection"));

const TUTOR_OPEN = "tutor-open";
const DETAIL_PAGES = { problems: "problem", learn: "lesson", "system-design": "design" } as const;

/** The page reference that the tutor gets for an address. */
export function tutorPageFor(pathname: string): TutorPage {
  const [section = "", slug] = pathname.split("/").filter(Boolean);
  if (slug && section in DETAIL_PAGES)
    return { page_type: DETAIL_PAGES[section as keyof typeof DETAIL_PAGES], page_id: slug };
  return { page_type: "app", page_id: "app" };
}

/** Tells the user that the backend is gone, and refreshes the page when it returns. */
function ConnectionBanner() {
  const client = useQueryClient();
  const health = useQuery(healthQuery);
  const down = isDown(health);
  const wasDown = useRef(false);
  useEffect(() => {
    if (wasDown.current && !down) {
      announce("Connected to the backend again.");
      void client.invalidateQueries({ predicate: (query) => query.queryKey[0] !== "health" });
    }
    wasDown.current = down;
  }, [down, client]);

  if (!down) return null;
  return (
    <div
      role="alert"
      className="flex shrink-0 items-center gap-2 border-b border-border bg-raised px-4 py-1.5"
    >
      <WarningIcon className="size-4 text-warning" />
      <p className="flex-1">Can&apos;t reach the backend. Check that the app is running.</p>
      <Button
        pending={health.isFetching}
        onClick={() => {
          void health.refetch();
        }}
      >
        Try again
      </Button>
    </div>
  );
}

const navLink =
  "flex h-8 items-center rounded-sm px-2 whitespace-nowrap text-text-secondary hover:bg-raised hover:text-text aria-[current=page]:bg-raised aria-[current=page]:text-text xl:px-3";

function IconLink({
  to,
  label,
  icon,
}: {
  to: "/settings" | "/about";
  label: string;
  icon: ReactNode;
}) {
  return (
    <Tooltip content={label}>
      <Link to={to} aria-label={label} className={cx(navLink, "w-8 justify-center px-0 xl:px-0")}>
        {icon}
      </Link>
    </Tooltip>
  );
}

/** The frame around every page: navigation, search, the page itself and the tutor panel beside it. */
export function Shell() {
  const product = useProductName();
  const pathname = useRouterState({ select: (state) => state.location.pathname });
  const main = useRef<HTMLElement>(null);
  const tutorHeading = useRef<HTMLHeadingElement>(null);
  const tutorToggle = useRef<HTMLButtonElement>(null);
  const [searchOpen, setSearchOpen] = useState(false);
  const [searchLoaded, setSearchLoaded] = useState(false);
  const [tutorOpen, setTutorOpen] = useState(() => localStorage.getItem(TUTOR_OPEN) === "true");
  const [override, setPage] = useState<TutorPage>();

  const openSearch = () => {
    setSearchLoaded(true);
    setSearchOpen(true);
  };
  useShortcut("Mod+K", openSearch);

  // A new page starts at its beginning for keyboard and screen reader users, as a full page load would.
  const previousPath = useRef(pathname);
  useEffect(() => {
    if (previousPath.current === pathname) return;
    previousPath.current = pathname;
    main.current?.focus({ preventScroll: true });
  }, [pathname]);

  const setOpen = useCallback((open: boolean) => {
    localStorage.setItem(TUTOR_OPEN, String(open));
    setTutorOpen(open);
  }, []);
  const toggleTutor = (open: boolean) => {
    setOpen(open);
    // The panel must exist before it can take focus.
    requestAnimationFrame(() => {
      (open ? tutorHeading : tutorToggle).current?.focus();
    });
  };
  const slot = useMemo(
    () => ({ page: override ?? tutorPageFor(pathname), isOpen: tutorOpen, setOpen, setPage }),
    [override, pathname, tutorOpen, setOpen],
  );

  return (
    <TutorSlotContext value={slot}>
      <div className="flex h-dvh flex-col">
        <a
          href="#main"
          onClick={(event) => {
            event.preventDefault();
            main.current?.focus();
          }}
          className="link absolute top-2 left-2 z-50 -translate-y-20 rounded-sm bg-raised px-3 py-1 focus:translate-y-0"
        >
          Skip to content
        </a>
        <header className="flex h-12 shrink-0 items-center gap-2 border-b border-border bg-surface px-3 xl:gap-4 xl:px-4">
          <div className="lg:hidden">
            <Suspense fallback={<div className="size-8" />}>
              <NavMenu />
            </Suspense>
          </div>
          <p className="truncate font-semibold">{product}</p>
          <nav aria-label="Main" className="ml-2 hidden gap-1 lg:flex">
            {NAV.map(({ to, label }) => (
              <Link key={to} to={to} activeOptions={{ exact: to === "/" }} className={navLink}>
                {label}
              </Link>
            ))}
          </nav>
          <div className="ml-auto flex items-center gap-1">
            <button
              type="button"
              onClick={openSearch}
              aria-keyshortcuts="Control+K Meta+K"
              className="mr-1 flex h-8 items-center gap-2 rounded-sm border border-control bg-background px-2 text-text-secondary hover:text-text"
            >
              <SearchIcon />
              <span className="max-xl:sr-only">Search</span>
              <span className="hidden lg:inline" aria-hidden="true">
                <Shortcut keys="Mod+K" />
              </span>
            </button>
            <div className="hidden items-center gap-1 lg:flex">
              <IconLink to="/settings" label="Settings" icon={<SettingsIcon />} />
              <IconLink to="/about" label="About" icon={<InfoIcon />} />
            </div>
            <Button
              ref={tutorToggle}
              variant="quiet"
              aria-expanded={tutorOpen}
              aria-controls="tutor-panel"
              onClick={() => {
                toggleTutor(!tutorOpen);
              }}
            >
              <PanelIcon />
              Tutor
            </Button>
          </div>
        </header>
        <ConnectionBanner />
        {/* Below 1024px the tutor goes under the page. It takes space from the page and never covers it. */}
        <div className="flex min-h-0 flex-1 flex-col lg:flex-row">
          <main
            ref={main}
            id="main"
            tabIndex={-1}
            data-scroll-restoration-id="main"
            className="relative @container min-h-0 min-w-0 flex-1 overflow-auto outline-none"
          >
            <Suspense fallback={<LoadingState label="Loading the page" />}>
              <Outlet />
            </Suspense>
          </main>
          {slot.page.page_type === "lesson" && (
            <Suspense>
              <AskAboutSelection key={slot.page.page_id} />
            </Suspense>
          )}
          <aside
            id="tutor-panel"
            aria-label="Tutor"
            hidden={!tutorOpen}
            className={cx(
              "min-h-0 shrink-0 flex-col border-border bg-surface max-lg:h-1/2 max-lg:border-t lg:w-80 lg:border-l xl:w-96",
              tutorOpen && "flex",
            )}
          >
            <div className="flex h-10 shrink-0 items-center justify-between border-b border-border pr-1 pl-4">
              <h2 ref={tutorHeading} tabIndex={-1} className="font-semibold outline-none">
                Tutor
              </h2>
              <IconButton
                label="Close tutor"
                icon={<CloseIcon />}
                onClick={() => {
                  toggleTutor(false);
                }}
              />
            </div>
            <div className="relative min-h-0 flex-1 overflow-auto">
              {tutorOpen && (
                <Suspense
                  fallback={
                    <div className="px-4">
                      <LoadingState label="Loading the tutor" />
                    </div>
                  }
                >
                  <TutorPanel />
                </Suspense>
              )}
            </div>
          </aside>
        </div>
      </div>
      {searchLoaded && (
        <Suspense>
          <SearchDialog open={searchOpen} onOpenChange={setSearchOpen} />
        </Suspense>
      )}
      <Notifications />
    </TutorSlotContext>
  );
}
