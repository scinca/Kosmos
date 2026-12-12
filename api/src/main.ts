import { StandardSchemaValidationPipe } from "@nestjs/common";
import { ConfigService } from "@nestjs/config";
import { NestFactory } from "@nestjs/core";
import { NodeAdapter } from "@nestjs/platform-node";
import { AppModule } from "./app.module.js";
import type { Environment } from "./config/configuration.js";
import { DocumentBuilder, SwaggerModule } from "@nestjs/swagger";

async function bootstrap() {
  const app = await NestFactory.create(AppModule, new NodeAdapter());
  app.setGlobalPrefix("api")


  const openApiConfig = new DocumentBuilder()
    .setTitle("Kosmos Api")
    .setDescription("description")
    .setVersion("1.0")
    .build()

  const documentFactory = SwaggerModule.createDocument(app, openApiConfig)
  SwaggerModule.setup("docs", app, documentFactory)
	app.useGlobalPipes(new StandardSchemaValidationPipe());
	const config = app.get(ConfigService<Environment, true>);
	await app.listen(config.get("PORT", { infer: true }));
}
await bootstrap();
