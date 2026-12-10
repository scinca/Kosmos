import { existsSync } from "node:fs";
import { loadEnvFile } from "node:process";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { defineConfig } from "drizzle-kit";

const envFile = fileURLToPath(new URL("./.env", import.meta.url));
if (existsSync(envFile)) loadEnvFile(envFile);

export default defineConfig({
	dialect: "sqlite",
	schema: "./database/drizzle_schema.ts",
	out: "./database/migrations",
	dbCredentials: {
		url: resolve(
			"./tmp",
			process.env.DB_DATABASE ?? "db.sqlite3",
		),
	},
});
