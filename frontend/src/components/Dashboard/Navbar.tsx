import { NavLink, Stack, Tooltip } from "@mantine/core";
import type { Icon } from "@phosphor-icons/react";
import { DevicesIcon, GearSixIcon, HouseIcon } from "@phosphor-icons/react";
import {
	ShieldCheckIcon,
	SquaresFourIcon,
} from "@phosphor-icons/react/dist/ssr";
import { Link, type LinkProps, useMatchRoute } from "@tanstack/react-router";

interface NavItem {
	icon: Icon;
	label: string;
	to: LinkProps["to"];
}

const navItems: NavItem[] = [
	{ icon: HouseIcon, label: "Home", to: "/" },
	{ icon: DevicesIcon, label: "Devices", to: "/devices" },
	{ icon: SquaresFourIcon, label: "Apps", to: "/apps" },
	{ icon: ShieldCheckIcon, label: "Policies", to: "/policies" },
	{ icon: GearSixIcon, label: "Settings", to: "/settings" },
];

export function Navbar({ open }: { open: boolean }) {
	const matchRoute = useMatchRoute();
	return (
		<Stack component="nav" gap={4} justify="space-between">
			{navItems.map((item) => (
				<Tooltip
					key={item.label}
					label={item.label}
					position="right"
					offset={16}
					disabled={open}
				>
					<NavLink
						component={Link}
						to={item.to}
						variant="filled"
						label={open ? item.label : undefined}
						leftSection={
							<item.icon
								size={25}
								style={{
									flexShrink: 0,
								}}
							/>
						}
						active={Boolean(matchRoute({ to: item.to }))}
					/>
				</Tooltip>
			))}
		</Stack>
	);
}
