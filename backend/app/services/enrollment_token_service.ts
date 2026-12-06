import { createHash } from "node:crypto";
import db from "@adonisjs/lucid/services/db";
import { DateTime } from "luxon";

const hash = (token: string) =>
	createHash("sha256").update(token).digest("hex");

export default class EnrollmentTokenService {
	async issue(deviceId: string, ttl: number): Promise<string> {
		return `${deviceId} ${ttl}`; // temporary
	}

	async consume(token: string): Promise<string | null> {
		const [row] = await db
			.from("enrollment_token")
			.where("token_hash", hash(token))
			.where("expires_at", DateTime.utc().toSQL())
			.delete()
			.returning("deviceId");

		return row?.deviceId ?? null;
	}
}
