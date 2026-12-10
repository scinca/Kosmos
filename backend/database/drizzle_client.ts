import { DatabaseSync } from "node:sqlite";
import { drizzle } from "drizzle-orm/node-sqlite";
import app from "@adonisjs/core/services/app";
import env from "#start/env";
import * as schema from "#database/drizzle_schema";

export const sqlite = new DatabaseSync(app.tmpPath(env.get("DB_DATABASE")));
sqlite.exec("PRAGMA foreign_keys = ON");

export const db = drizzle({ client: sqlite, schema });
export type AppDatabase = typeof db;
