import { BaseModel, belongsTo, column } from "@adonisjs/lucid/orm";
import type { DateTime } from "luxon";
import { type BelongsTo } from "@adonisjs/lucid/types/relations";
import Device from "./device.ts";

export default class EnrollmentToken extends BaseModel {
	static table = "enrollment_tokens";

	@column({ isPrimary: true })
	declare id: number;

	@column({ columnName: "token_hash" })
	declare tokenHash: string;

	@column({ columnName: "device_id" })
	declare deviceId: string;

	@column.dateTime({ columnName: "expires_at" })
	declare expiresAt: DateTime;

	@column.dateTime({ columnName: "created_at", autoCreate: true })
	declare createdAt: DateTime;

	@column.dateTime({ columnName: "updated_at", autoCreate: true, autoUpdate: true })
	declare updatedAt: DateTime;

	@belongsTo(() => Device)
	declare device: BelongsTo<typeof Device>;
}
