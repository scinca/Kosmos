import { ActionIcon, AppShell, Divider, Group, Title } from "@mantine/core";
import { useDisclosure } from "@mantine/hooks";
import { SidebarSimpleIcon } from "@phosphor-icons/react";
import { Outlet } from "@tanstack/react-router";
import { Navbar } from "@/components/Dashboard/Navbar";

export function DashboardLayout() {
	const [open, { toggle }] = useDisclosure(true);
	return (
		<AppShell
			padding="md"
			navbar={{
				width: open ? 260 : 70,
				breakpoint: "sm",
			}}
			transitionDuration={300}
			transitionTimingFunction="ease"
		>
			<AppShell.Navbar p="sm" style={{ justifyContent: "space-between" }}>
				<AppShell.Section>
					<Group
						justify="space-between"
						wrap="nowrap"
						mb="sm"
						p="xs"
						style={{ overflow: "hidden" }}
					>
						{open && <Title order={3}>Dashboard</Title>}
						<ActionIcon
							color="gray"
							fw="700"
							size="lg"
							variant="subtle"
							onClick={toggle}
							aria-label={open ? "Collapse Sidebar" : "Open Sidebar"}
							aria-expanded={open}
						>
							<SidebarSimpleIcon size={25} />
						</ActionIcon>
					</Group>
					<Divider pb="md" />
				</AppShell.Section>
				<AppShell.Section>
					<Navbar open={open} />
				</AppShell.Section>
				<AppShell.Section>
					<Divider variant="solid" />
				</AppShell.Section>
			</AppShell.Navbar>
			<AppShell.Main>
				<Outlet />
			</AppShell.Main>
		</AppShell>
	);
}
