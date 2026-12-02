import { useState } from "react";
import { Link, useLocation, type LinkProps } from "@tanstack/react-router";
import { NavLink, Stack, ActionIcon, Tooltip } from "@mantine/core";
import { HouseIcon, GearSixIcon, ListIcon, type Icon } from "@phosphor-icons/react";

interface NavItem {
  icon: Icon;
  label: string;
  to: LinkProps["to"];
}

export interface NavigationProps {
  open: boolean;
  onToggle: () => void;
}

const navLinks: NavItem[] = [
  { icon: HouseIcon, label: "Home", to: "/" },
  { icon: GearSixIcon, label: "Settings", to: "/settings"}
];

export default function Navigation({open, onToggle}: NavigationProps) {
  const pathname = useLocation({ select: (location) => location.pathname });

  return (
    <Stack gap="xs" w={open ? 220 : 52} p="xs">
      <ActionIcon
        variant="subtle"
        size="lg"
        onClick={onToggle}
        aria-label="Toggle navigation"
      >
        <ListIcon size={20} />
      </ActionIcon>

      {navLinks.map(({ icon: IconComponent, label, to }) => (
        <Tooltip key={to} label={label} position="right" disabled={open}>
          <NavLink
            label={open ? label : undefined}
            aria-label={label}
            leftSection={<IconComponent size={20} />}
            active={pathname === to}
            renderRoot={(props) => <Link {...props} to={to} />}
          />
        </Tooltip>
      ))}
    </Stack>
  );
}
