import { pgTable, uuid, text } from "drizzle-orm/pg-core";

export const devices = pgTable("devices", {
  id: uuid().primaryKey(),
  name: text("name").notNull()
})

export type Device = typeof devices.$inferSelect
