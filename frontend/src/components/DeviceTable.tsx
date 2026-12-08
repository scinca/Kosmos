import { ActionIcon, Badge, Checkbox, Menu, Table } from "@mantine/core";
import { type MantineColor } from "@mantine/core";
import { DotsThreeVerticalIcon, TrashIcon } from "@phosphor-icons/react";

interface RowData {
	Id: string;
	Name: string;
	Status: Status;
	OSVersion: string;
	CurrentUser: string;
}

export default function DeviceTable() {
	const rows = getRowData();
	return (
		<Table>
			<Table.Thead>
				<Table.Tr>
					<Table.Th>
						<Checkbox label="Select all" />
					</Table.Th>
					<Table.Th>Id</Table.Th>
					<Table.Th>Name</Table.Th>
					<Table.Th>Status</Table.Th>
					<Table.Th>OS/Version</Table.Th>
					<Table.Th>Current User</Table.Th>
					<Table.Th>Quick actions</Table.Th>
				</Table.Tr>
			</Table.Thead>
			<Table.Tbody>
				{rows.map((item) => (
					<Table.Tr key={item.Id}>
						<Table.Td>
							<Checkbox />
						</Table.Td>
						<Table.Td>{item.Id}</Table.Td>
						<Table.Td>{item.Name}</Table.Td>
						<Table.Td>
							<StatusBadge status={item.Status} />
						</Table.Td>
						<Table.Td>{item.OSVersion}</Table.Td>
						<Table.Td>{item.CurrentUser}</Table.Td>
						<Table.Td>
							<QuickOptions />
						</Table.Td>
					</Table.Tr>
				))}
			</Table.Tbody>
		</Table>
	);
}

type Status = "Offline" | "Healthy" | "Needs attention";

const StatusColor: Record<Status, MantineColor> = {
	Offline: "gray",
	Healthy: "green",
	"Needs attention": "orange",
};

function StatusBadge({ status }: { status: Status }) {
	return (
		<Badge color={StatusColor[status]} variant="light" radius="sm">
			{status}
		</Badge>
	);
}

function getRowData(): RowData[] {
	return [
		{
			Id: "1",
			Name: "ThinkPad T410",
			Status: "Offline",
			OSVersion: "Debian 13",
			CurrentUser: "-",
		},
	];
}

function QuickOptions() {
	return (
		<Menu shadow="md" width={200}>
			<Menu.Target>
				<ActionIcon variant="default">
					<DotsThreeVerticalIcon />
				</ActionIcon>
			</Menu.Target>
			<Menu.Dropdown>
				<Menu.Label>Quick Actions</Menu.Label>
				<Menu.Item>Test</Menu.Item>

				<Menu.Divider />
				<Menu.Label>Danger Zone</Menu.Label>
				<Menu.Item color="red" leftSection={<TrashIcon size={14} />}>
					Delete
				</Menu.Item>
			</Menu.Dropdown>
		</Menu>
	);
}
