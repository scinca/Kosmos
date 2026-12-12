import { defineConfig } from "drizzle-kit";

const connectionString = process.env.CONNECTION_STRING;
if (!connectionString) {
	throw Error("No connection string");
}

export default defineConfig({
	dialect: "postgresql",
	schema: "./db/schema.ts",
	out: "./drizzle",
	dbCredentials: {
		url: connectionString,
	},
});
