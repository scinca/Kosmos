import { BaseModel, beforeCreate, column } from "@adonisjs/lucid/orm";
import { randomUUIDv7 } from "crypto";
import type { DateTime } from "luxon";

export default class EnrollmentToken extends BaseModel {
	@column({ isPrimary: true })
	declare id: string;

	@column()
	declare tokenHash: string;

	@column()
	declare deviceId: string;

	@column.dateTime()
	declare expiresAt: DateTime;

	@column.dateTime({ autoCreate: true })
	declare createdAt: DateTime;

	@beforeCreate()
	static assignId(token: EnrollmentToken) {
		token.id = randomUUIDv7();
	}
}
