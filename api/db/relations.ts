import { defineRelations } from "drizzle-orm";
import * as schema from "./schema.js";

export const relations = defineRelations(schema, (r) => ({
	devices: {
		enrollmentTokens: r.many.enrollmentTokens(),
	},
	enrollmentTokens: {
		devices: r.one.devices({
			from: r.enrollmentTokens.deviceId,
			to: r.devices.id,
		}),
	},
}));
