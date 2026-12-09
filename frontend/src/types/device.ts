export type DeviceStatus = "Offline" | "Healthy" | "Needs attention";

export interface Device {
	Id: string;
	Name: string;
	Status: DeviceStatus;
	OSVersion: string;
	CurrentUser: string;
}
