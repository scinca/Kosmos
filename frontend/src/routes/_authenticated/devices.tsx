import { Group, Title } from "@mantine/core";
import { createFileRoute } from "@tanstack/react-router";
import DeviceTable from "@/components/Table/DeviceTable";

export const Route = createFileRoute("/_authenticated/devices")({
	component: RouteComponent,
});

function RouteComponent() {
	return (
		<>
			<Title order={1}>Devices</Title>
			<Group></Group>
			<DeviceTable />
		</>
	);
}
