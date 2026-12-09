import { ActionIcon, Menu } from "@mantine/core";
import {
	DotsThreeVerticalIcon,
	TrashIcon,
} from "@phosphor-icons/react/dist/ssr";
export function QuickActions() {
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
