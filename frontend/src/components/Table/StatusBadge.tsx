import { Badge, type MantineColor } from "@mantine/core";

export type Status = "Offline" | "Healthy" | "Needs attention";

export const StatusColor: Record<Status, MantineColor> = {
	Offline: "gray",
	Healthy: "green",
	"Needs attention": "orange",
};

export function StatusBadge({ status }: { status: Status }) {
	return (
		<Badge color={StatusColor[status]} variant="light" radius="sm">
			{status}
		</Badge>
	);
}
