import { Title } from "@mantine/core";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_authed/settings")({
	component: RouteComponent,
});

function RouteComponent() {
	return <Title order={1}>Settings</Title>;
}
