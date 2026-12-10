import { BaseModel, beforeCreate, column, hasMany } from "@adonisjs/lucid/orm";
import { type HasMany } from "@adonisjs/lucid/types/relations";
import { randomUUIDv7 } from "node:crypto";
import type { DateTime } from "luxon";
import EnrollmentToken from "./enrollment_token.ts";

export default class Device extends BaseModel {
	static table = "devices";

	@column({ isPrimary: true })
	declare id: string;

	@column({ columnName: "name" })
	declare name: string;

	@column.dateTime({ columnName: "created_at", autoCreate: true })
	declare createdAt: DateTime;

	@column.dateTime({ columnName: "updated_at", autoCreate: true, autoUpdate: true })
	declare updatedAt: DateTime | null;

	@hasMany(() => EnrollmentToken)
	declare enrollmentTokens: HasMany<typeof EnrollmentToken>;

	@beforeCreate()
	static assignId(device: Device) {
		device.id = randomUUIDv7();
	}
}
