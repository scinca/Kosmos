import { pgTable, text, uuid } from "drizzle-orm/pg-core";
import { at } from "./date.js";

export const devices = pgTable("devices", {
	id: uuid().primaryKey(),
	name: text("name").notNull(),
});

export type Device = typeof devices.$inferSelect;

export const enrollmentTokens = pgTable("enrollment_tokens", {
	id: uuid().primaryKey(),
	tokenHash: text().notNull().unique(),
	deviceId: uuid()
		.notNull()
		.references(() => devices.id, {
			onDelete: "cascade",
    }),
	expiry: at("expiresAt")
});

export type NewToken = typeof enrollmentTokens.$inferInsert;
