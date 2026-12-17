import {
	BadRequestException,
	Body,
	Controller,
	Headers,
	Post, Req,
	UnauthorizedException,
} from "@nestjs/common";
import { z } from "zod";
import { EnrollmentService } from "./enrollment.service.js";

@Controller("enroll")
export class EnrollmentController {
	constructor(private readonly enrollmentService: EnrollmentService) {}

	@Post("tokens")
	issueEnrollmentToken() {
		return this.enrollmentService.issueToken();
	}

	@Post()
	async startEnrollment(
		@Headers("authorization") authorization: string | undefined,
		@Req() req: Request,
	) {
		const token = authorization?.match(/^Bearer (.+)$/i)?.[1];
		if (!token) {
			throw new UnauthorizedException();
		}

		if(!Buffer.isBuffer(req.body) || req.body.length === 0) {
			throw new BadRequestException("Missing CSR body");
		}


		const cert = await this.enrollmentService.enroll(token, req.body);

		return { certificate: cert };
	}
}
