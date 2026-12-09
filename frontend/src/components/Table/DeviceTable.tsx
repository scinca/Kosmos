import { ActionIcon, Checkbox, Menu, Table } from "@mantine/core";
import {
	createPaginatedRowModel,
	rowPaginationFeature,
	tableFeatures,
	useTable,
	type ColumnDef,
} from "@tanstack/react-table";
import { DotsThreeVerticalIcon, TrashIcon } from "@phosphor-icons/react";
import type { Device } from "@/types/device";
import { StatusBadge } from "./StatusBadge";
import { mockData } from "./dummy";

const features = tableFeatures({
	rowPaginationFeature,
	paginatedRowModel: createPaginatedRowModel(),
});

const columns: ColumnDef<typeof features, Device>[] = [
	{
		id: "selection",
		header: () => <Checkbox label="Select all" />,
		cell: () => <Checkbox />,
	},
	{
		accessorKey: "Id",
		header: "Id",
	},
	{
		accessorKey: "Name",
		header: "Name",
	},
	{
		accessorKey: "Status",
		header: "Status",
		cell: ({ row }) => <StatusBadge status={row.original.Status} />,
	},
	{
		accessorKey: "OSVersion",
		header: "OS/Version",
	},
	{
		accessorKey: "CurrentUser",
		header: "Current User",
	},
	{
		id: "actions",
		header: "Quick actions",
		cell: () => <QuickOptions />,
	},
];

export default function DeviceTable() {
	const table = useTable({
		features,
		columns,
		data: mockData,
		initialState: {
			pagination: {
				pageIndex: 0,
				pageSize: 10,
			},
		},
	});

	return (
		<Table>
			<Table.Thead>
				{table.getHeaderGroups().map((headerGroup) => (
					<Table.Tr key={headerGroup.id}>
						{headerGroup.headers.map((header) => (
							<Table.Th key={header.id} colSpan={header.colSpan}>
								{header.isPlaceholder ? null : (
									<table.FlexRender header={header} />
								)}
							</Table.Th>
						))}
					</Table.Tr>
				))}
			</Table.Thead>
			<Table.Tbody>
				{table.getRowModel().rows.map((row) => (
					<Table.Tr key={row.id}>
						{row.getAllCells().map((cell) => (
							<Table.Td key={cell.id}>
								<table.FlexRender cell={cell} />
							</Table.Td>
						))}
					</Table.Tr>
				))}
			</Table.Tbody>
		</Table>
	);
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
