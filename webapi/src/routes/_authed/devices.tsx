import { Title } from "@mantine/core";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_authed/devices")({
	component: DevicePage,
});

function DevicePage() {
	return <Title order={1}>Devices</Title>;
}
