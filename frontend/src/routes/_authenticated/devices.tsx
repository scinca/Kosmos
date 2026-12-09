import { Button, Group, Title } from "@mantine/core";
import { PlusIcon } from "@phosphor-icons/react/dist/ssr";
import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";
import DeviceTable from "@/components/Table/DeviceTable";

const searchSchema = z.object({
	page: z.number().int().min(0).catch(0),
	pageSize: z.number().int().max(100).catch(25),
});

export const Route = createFileRoute("/_authenticated/devices")({
	validateSearch: searchSchema,
	component: RouteComponent,
});

function RouteComponent() {
	return (
		<>
			<Title order={1}>Devices</Title>
			<Group justify="space-between" mb={25}>
				<Title order={2}>All Devices</Title>
				<Button leftSection={<PlusIcon size={20} />}>Add Device</Button>
			</Group>

			<DeviceTable />
		</>
	);
}
