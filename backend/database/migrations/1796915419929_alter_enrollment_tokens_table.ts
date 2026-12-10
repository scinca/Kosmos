import { BaseSchema } from "@adonisjs/lucid/schema";

export default class extends BaseSchema {
	protected tableName = "enrollment_tokens";

	async up() {
		this.schema.alterTable(this.tableName, (table) => {
			table.foreign("device_id").references("devices.id").onDelete("CASCADE");
		});
	}

	async down() {
		this.schema.alterTable(this.tableName, (table) => {
			table.dropForeign("device_id");
		});
	}
}
