import { Module } from "@nestjs/common";
import { ConfigModule, type ConfigType } from "@nestjs/config";
import { DrizzleModule } from "@nestjs/drizzle";
import { drizzle } from "drizzle-orm/node-postgres";
import { relations } from "../db/relations.js";
import { CaService } from "./ca/ca.service.js";
import appConfiguration from "./config/app.configuration.js";
import caConfiguration from "./config/ca.configuration.js";
import databaseConfiguration from "./config/database.configuration.js";
import { environmentSchema } from "./config/environment.js";
import { EnrollmentController } from "./enrollment/enrollment.controller.js";
import { EnrollmentService } from "./enrollment/enrollment.service.js";

@Module({
	imports: [
		ConfigModule.forRoot({
			isGlobal: true,
			load: [appConfiguration, caConfiguration, databaseConfiguration],
			cache: true,
			validationSchema: environmentSchema,
		}),
		DrizzleModule.forRootAsync({
			imports: [ConfigModule],
			inject: [databaseConfiguration.KEY],
			useFactory: (database: ConfigType<typeof databaseConfiguration>) => ({
				drizzle,
				relations: relations,
				connection: database.connectionString,
			}),
		}),
	],
	controllers: [EnrollmentController],
	providers: [EnrollmentService, CaService],
})
export class AppModule {}
