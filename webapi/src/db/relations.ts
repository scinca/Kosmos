import { defineRelations } from "drizzle-orm";
import * as schema from "./schema.ts";

export const relations = defineRelations(schema, (r) => ({
	enrollmentTokens: { tenants: r.many.enrollmentTokens() },
	devices: { tenants: r.many.devices() },
}));
