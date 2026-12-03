import { Title } from "@mantine/core";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_authed/settings")({
	component: SettingsPage,
});

function SettingsPage() {
	return <Title order={1}>Settings</Title>;
}
