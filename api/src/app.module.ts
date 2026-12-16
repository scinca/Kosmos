import { relations } from "@db/relations.js";
import { Module } from "@nestjs/common";
import { ConfigModule, ConfigService } from "@nestjs/config";
import { DrizzleModule } from "@nestjs/drizzle";
import { ServeStaticModule } from "@nestjs/serve-static";
import { drizzle } from "drizzle-orm/node-postgres";
import { CaService } from "./ca/ca.service.js";
import { type Environment, environmentSchema } from "./config/configuration.js";
import { EnrollmentController } from "./enrollment/enrollment.controller.js";
import { EnrollmentService } from "./enrollment/enrollment.service.js";

const serveFrontend =
	process.env.NODE_ENV === "production"
		? [
				ServeStaticModule.forRoot({
					rootPath: process.env.FRONTEND_DIST,
				}),
			]
		: [];

@Module({
	imports: [
		...serveFrontend,
		ConfigModule.forRoot({
			isGlobal: true,
			cache: true,
			validationSchema: environmentSchema,
		}),
		DrizzleModule.forRootAsync({
			imports: [ConfigModule],
			inject: [ConfigService],
			useFactory: (config: ConfigService<Environment, true>) => ({
				drizzle,
				relations: relations,
				connection: config.get<string>("CONNECTION_STRING"),
			}),
		}),
	],
	controllers: [EnrollmentController],
	providers: [EnrollmentService, CaService],
})
export class AppModule {}
