import { integer, sqliteTable, text } from "drizzle-orm/sqlite-core";

export const users = sqliteTable("users", {
	id: integer("id").primaryKey({ autoIncrement: true }),
	fullName: text("full_name"),
	email: text("email", { length: 254 }).notNull().unique(),
	password: text("password").notNull(),
	createdAt: text("created_at").notNull(),
	updatedAt: text("updated_at"),
});

export const authAccessTokens = sqliteTable("auth_access_tokens", {
	id: integer("id").primaryKey({ autoIncrement: true }),
	tokenableId: integer("tokenable_id")
		.notNull()
		.references(() => users.id, { onDelete: "cascade" }),
	type: text("type").notNull(),
	name: text("name"),
	hash: text("hash").notNull(),
	abilities: text("abilities").notNull(),
	createdAt: text("created_at"),
	updatedAt: text("updated_at"),
	lastUsedAt: text("last_used_at"),
	expiresAt: text("expires_at"),
});

export const devices = sqliteTable("devices", {
	id: text("id").primaryKey(),
	name: text("name").notNull(),
	createdAt: text("created_at").notNull(),
	updatedAt: text("updated_at"),
});

export const enrollmentTokens = sqliteTable("enrollment_tokens", {
	id: integer("id").primaryKey({ autoIncrement: true }),
	tokenHash: text("token_hash").notNull().unique(),
	deviceId: text("device_id")
		.notNull()
		.references(() => devices.id, { onDelete: "cascade" }),
	expiresAt: text("expires_at").notNull(),
	createdAt: text("created_at").notNull(),
	updatedAt: text("updated_at"),
});
