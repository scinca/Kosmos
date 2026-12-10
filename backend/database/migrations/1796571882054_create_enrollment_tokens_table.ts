import { BaseSchema } from "@adonisjs/lucid/schema";

export default class extends BaseSchema {
	protected tableName = "enrollment_tokens";

	async up() {
		this.schema.createTable(this.tableName, (table) => {
			table.increments("id");
			table.string("token_hash").notNullable().unique();
			table.uuid("device_id").notNullable();
			table.timestamp("expires_at").notNullable();

			table.timestamp("created_at").notNullable();
			table.timestamp("updated_at").nullable();
		});
	}

	async down() {
		this.schema.dropTable(this.tableName);
	}
}
