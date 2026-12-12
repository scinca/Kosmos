import {
	Body,
	Controller,
	Headers,
	Post,
	UnauthorizedException,
} from "@nestjs/common";
import { z } from "zod";
import type { EnrollmentService } from "./enrollment.service.js";

const enrollmentSchema = z.object({
	csr: z
		.string()
		.startsWith("-----BEGIN CERTIFICATE REQUEST-----")
		.endsWith("-----END CERTIFICATE REQUEST-----"),
});

type EnrollmentRequest = z.infer<typeof enrollmentSchema>;

@Controller("enrollment")
export class EnrollmentController {
	constructor(private readonly enrollmentService: EnrollmentService) {}

	@Post("tokens")
	issueEnrollmentToken() {
		return this.enrollmentService.issueToken();
	}

	@Post()
	async startEnrollment(
		@Headers("authorization") authorization: string | undefined,
		@Body({ schema: enrollmentSchema }) enrollment: EnrollmentRequest,
	) {
		const token = authorization?.match(/^Bearer (.+)$/i)?.[1];
		if (!token) {
			throw new UnauthorizedException();
		}

		const cert = await this.enrollmentService.enroll(token, enrollment.csr);

		return { certificate: cert };
	}
}
