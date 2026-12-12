import { Module } from "@nestjs/common";
import { ConfigModule, ConfigService } from "@nestjs/config";
import { DrizzleModule } from "@nestjs/drizzle";
import { drizzle } from "drizzle-orm/node-postgres";
import { relations } from "../db/relations.js";
import { EnrollmentController } from "./enrollment/enrollment.controller.js";
import { EnrollmentService } from "./enrollment/enrollment.service.js";
import { CaService } from "./ca/ca.service.js";

@Module({
	imports: [
		ConfigModule.forRoot({ isGlobal: true }),
		DrizzleModule.forRootAsync({
			imports: [ConfigModule],
			inject: [ConfigService],
			useFactory: (configService: ConfigService) => ({
				drizzle,
				relations: relations,
				connection: configService.getOrThrow<string>("CONNECTION_STRING"),
			}),
		}),
	],
	controllers: [EnrollmentController],
	providers: [EnrollmentService, CaService],
})
export class AppModule {}
