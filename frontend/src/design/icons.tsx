import type { ReactNode } from "react";

/** Decorative by default. The control around an icon provides its name. */
function icon(paths: ReactNode) {
  return function Icon({ className = "size-4" }: { className?: string }) {
    return (
      <svg
        viewBox="0 0 16 16"
        className={`shrink-0 ${className}`}
        fill="none"
        stroke="currentColor"
        strokeWidth="1.5"
        strokeLinecap="round"
        strokeLinejoin="round"
        aria-hidden="true"
      >
        {paths}
      </svg>
    );
  };
}

export const CheckIcon = icon(<path d="m3 8.5 3.2 3L13 4.5" />);
export const ChevronDownIcon = icon(<path d="m4 6 4 4 4-4" />);
export const CloseIcon = icon(<path d="m4 4 8 8m0-8-8 8" />);
export const ExternalIcon = icon(<path d="M6 3.5H3v9.5h9.5v-3M9 3h4v4m0-4L7.5 8.5" />);
export const ErrorIcon = icon(
  <>
    <circle cx="8" cy="8" r="6" />
    <path d="M8 5v3.5M8 11v.01" />
  </>,
);
export const InfoIcon = icon(
  <>
    <circle cx="8" cy="8" r="6" />
    <path d="M8 7.5V11M8 5v.01" />
  </>,
);
export const MenuIcon = icon(<path d="M2.5 4.5h11m-11 3.5h11m-11 3.5h11" />);
export const PanelIcon = icon(<path d="M2.5 3h11v10h-11zM10 3v10" />);
export const SearchIcon = icon(
  <>
    <circle cx="7" cy="7" r="4.25" />
    <path d="m10.25 10.25 3.25 3.25" />
  </>,
);
export const SettingsIcon = icon(<path d="M2.5 4.5h6m3 0h2m-11 7h2m3 0h6M10 3v3M6 10v3" />);
export const SortAscendingIcon = icon(<path d="M8 12.5v-9M4.5 7 8 3.5 11.5 7" />);
export const SortDescendingIcon = icon(<path d="M8 3.5v9M4.5 9 8 12.5 11.5 9" />);
export const WarningIcon = icon(<path d="M8 2.5 14 13H2zM8 6.5v3M8 11.2v.01" />);
