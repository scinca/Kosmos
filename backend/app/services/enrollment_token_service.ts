import { createHash, randomBytes } from "node:crypto";
import { and, eq, gt } from "drizzle-orm";
import { DateTime } from "luxon";
import config from "#config/enrollment";
import { db } from "#database/drizzle_client";
import { enrollmentTokens } from "#database/drizzle_schema";

function hashToken(token: string): string {
	return createHash("sha256").update(token).digest("hex");
}

export default class EnrollmentTokenService {
	async issue(deviceId: string): Promise<string> {
		const token = randomBytes(32).toString("base64url");
		const now = DateTime.utc();

		await db.insert(enrollmentTokens).values({
			tokenHash: hashToken(token),
			deviceId,
			expiresAt: now.plus({ seconds: config.tokenTTL }).toISO()!,
			createdAt: now.toISO()!,
		});
		return token;
	}

	async consume(token: string): Promise<string | null> {
		const [row] = await db
			.delete(enrollmentTokens)
			.where(
				and(
					eq(enrollmentTokens.tokenHash, hashToken(token)),
					gt(enrollmentTokens.expiresAt, DateTime.utc().toISO()!),
				),
			)
			.returning({ deviceId: enrollmentTokens.deviceId });

		return row?.deviceId ?? null;
	}
}
