import { StandardSchemaValidationPipe } from "@nestjs/common";
import type { ConfigType } from "@nestjs/config";
import { NestFactory } from "@nestjs/core";
import { NodeAdapter } from "@nestjs/platform-node";
import { AppModule } from "./app.module.js";
import appConfiguration from "./config/app.configuration.js";

async function bootstrap() {
	const app = await NestFactory.create(AppModule, new NodeAdapter());
	app.useGlobalPipes(new StandardSchemaValidationPipe());
	const config = app.get<ConfigType<typeof appConfiguration>>(
		appConfiguration.KEY,
	);
	await app.listen(config.port);
}
await bootstrap();
