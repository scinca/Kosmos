import { Badge, type MantineColor } from "@mantine/core";
import type { DeviceStatus } from "@/types/device";

export const StatusColor: Record<DeviceStatus, MantineColor> = {
	Offline: "gray",
	Healthy: "green",
	"Needs attention": "orange",
};

export function StatusBadge({ status }: { status: DeviceStatus }) {
	return (
		<Badge color={StatusColor[status]} variant="light" radius="sm">
			{status}
		</Badge>
	);
}
