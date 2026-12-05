import * as p from "drizzle-orm/pg-core";
import { v7 as uuidv7 } from "uuid";

const DAY = 86_000_000;

export const tenants = p.pgTable("tenants", {
	id: p
		.uuid()
		.primaryKey()
		.$defaultFn(() => uuidv7()),
	name: p.text().notNull(),
});

export const enrollmentTokens = p.pgTable("enrollmentTokens", {
	id: p.integer().primaryKey().generatedAlwaysAsIdentity(),
	token: p.text().notNull(),
	expiresAtUtc: p
		.timestamp("expiryUtc", { withTimezone: true })
		.notNull()
		.$defaultFn(() => new Date(Date.now() + DAY)),

	deviceId: p
		.uuid()
		.notNull()
		.references(() => tenants.id),

	tenantId: p
		.uuid()
		.notNull()
		.references(() => tenants.id),
});

export const devices = p.pgTable("devices", {
	id: p.uuid().primaryKey(),

	tenantId: p
		.uuid()
		.notNull()
		.references(() => tenants.id),
});
