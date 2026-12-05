import { defineRelations } from "drizzle-orm";
import * as schema from "./schema.ts";

export const relations = defineRelations(schema, (r) => ({
	tenants: {
		devices: r.many.devices(),
		enrollmentTokens: r.many.enrollmentTokens(),
	},
	enrollmentTokens: {
		tenant: r.one.tenants({
			from: r.enrollmentTokens.tenantId,
			to: r.tenants.id,
		}),
		devices: r.one.devices({
			from: r.enrollmentTokens.deviceId,
			to: r.devices.id,
		}),
	},
	devices: {
		tenant: r.one.tenants({
			from: r.devices.tenantId,
			to: r.tenants.id,
		}),
		enrollmentTokens: r.many.enrollmentTokens(),
	},
}));
