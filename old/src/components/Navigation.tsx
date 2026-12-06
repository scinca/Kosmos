import {
	ActionIcon,
	Box,
	Divider,
	Group,
	NavLink,
	Stack,
	Title,
	Tooltip,
} from "@mantine/core";
import {
	DevicesIcon,
	GearSixIcon,
	HouseIcon,
	type Icon,
	SidebarSimpleIcon,
	SignOutIcon,
	UserSwitchIcon,
} from "@phosphor-icons/react";
import { Link, type LinkProps, useMatchRoute } from "@tanstack/react-router";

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
	{ icon: DevicesIcon, label: "Devices", to: "/devices" },
	{ icon: GearSixIcon, label: "Settings", to: "/settings" },
];

const footerActions = [
	{ icon: UserSwitchIcon, label: "Change account", onClick: () => {} },
	{ icon: SignOutIcon, label: "Logout", onClick: () => {} },
];

export default function Navigation({ open, onToggle }: NavigationProps) {
	const matchRoute = useMatchRoute();

	return (
		<Stack
			component="nav"
			h="100%"
			justify="space-between"
			p="xs"
			style={{ overflow: "hidden" }}
		>
			<Box>
				<Group justify="space-between" wrap="nowrap" mih={44} mb="sm">
					{open && <Title order={3}>Kosmos</Title>}
					<Tooltip
						key="Toggle navigation"
						label="Open Sidebar"
						position="right"
						disabled={open}
					>
						<ActionIcon
							variant="subtle"
							color="gray"
							h={44}
							w={49}
							onClick={onToggle}
							aria-label="Toggle navigation"
							aria-expanded={open}
						>
							<SidebarSimpleIcon size={25} />
						</ActionIcon>
					</Tooltip>
				</Group>

				<Divider mb="xs" />

				<Stack gap={4}>
					{navLinks.map(({ icon: IconComponent, label, to }) => {
						const isActive = Boolean(matchRoute({ to, fuzzy: to !== "/" })); // returns false or an object.

						return (
							<Tooltip
								key={label}
								label={label}
								position="right"
								disabled={open}
							>
								<NavLink
									component={Link}
									to={to}
									active={isActive}
									label={open ? label : undefined}
									leftSection={
										<IconComponent size={25} style={{ flexShrink: 0 }} />
									}
									mih={44}
									px={12}
									aria-label={label}
									bdrs="sm"
								/>
							</Tooltip>
						);
					})}
				</Stack>
			</Box>

			<Box>
				<Divider mb="xs" />
				<Stack gap={4}>
					{footerActions.map(({ icon: IconComponent, label, onClick }) => (
						<Tooltip key={label} label={label} position="right" disabled={open}>
							<NavLink
								component="button"
								type="button"
								onClick={onClick}
								label={open ? label : undefined}
								leftSection={
									<IconComponent size={25} style={{ flexShrink: 0 }} />
								}
								mih={44}
								px={12}
								aria-label={label}
								bdrs="sm"
							/>
						</Tooltip>
					))}
				</Stack>
			</Box>
		</Stack>
	);
}
