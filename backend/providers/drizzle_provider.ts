export default class DrizzleProvider {
	async start() {
		await import("#database/drizzle_client");
	}

	async shutdown() {
		const { sqlite } = await import("#database/drizzle_client");
		if (sqlite.isOpen) sqlite.close();
	}
}
