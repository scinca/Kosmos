import { createHash, randomBytes } from "node:crypto";
import db from "@adonisjs/lucid/services/db";
import { DateTime } from "luxon";
import config from "#config/enrollment";
import EnrollmentToken from "#models/enrollment_token";

function hashToken(token: string): string {
	return createHash("sha256").update(token).digest("hex");
}

export default class EnrollmentTokenService {
	async issue(deviceId: string): Promise<string> {
		const token = randomBytes(32).toString("base64url");

		await EnrollmentToken.create({
			tokenHash: hashToken(token),
			deviceId: deviceId,
			expiresAt: DateTime.utc().plus({ seconds: config.tokenTTL }),
		});
		return token;
	}

	async consume(token: string): Promise<string | null> {
		const [row] = await db
			.from(EnrollmentToken.table)
			.where("token_hash", hashToken(token))
			.where("expires_at", ">", DateTime.utc().toJSDate())
			.delete()
			.returning("device_id");

		return row?.deviceId ?? null;
	}
}
