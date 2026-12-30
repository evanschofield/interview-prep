import { useNavigate } from "@tanstack/react-router";

import { IconButton } from "../design/Button";
import { MenuIcon } from "../design/icons";
import { Menu } from "../design/Menu";
import { NAV } from "./nav";

const ITEMS = [
  ...NAV,
  { to: "/settings", label: "Settings" },
  { to: "/about", label: "About" },
] as const;

/** The navigation in windows too narrow for the row of links. */
export default function NavMenu() {
  const navigate = useNavigate();
  return (
    <Menu
      trigger={<IconButton label="Menu" icon={<MenuIcon />} />}
      items={ITEMS.map(({ to, label }) => ({
        id: to,
        label,
        onSelect: () => {
          void navigate({ to });
        },
      }))}
    />
  );
}
