import { Module } from "@nestjs/common";
import { AppController } from "./app.controller.js";
import { AppService } from "./app.service.js";
import { EnrollmentController } from './enrollment/enrollment.controller.js';
import { EnrollmentService } from './enrollment/enrollment.service.js';
import { ConfigModule } from "@nestjs/config";

@Module({
	imports: [ConfigModule.forRoot()],
	controllers: [AppController, EnrollmentController],
	providers: [AppService, EnrollmentService],
})
export class AppModule {}
