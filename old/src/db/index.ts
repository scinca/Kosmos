import { drizzle } from "drizzle-orm/node-postgres";
import { relations } from "./relations.ts";

const dbUrl = process.env.DATABASE_URL;
if (!dbUrl) {
	throw new Error("DATABASE_URL is required in .env or .env.local");
}

export const db = drizzle(dbUrl, { relations });
