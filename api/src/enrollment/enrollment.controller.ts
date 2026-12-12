import { Body, Controller, Post } from "@nestjs/common";
import { z } from "zod";

const enrollmentSchema = z.object({
	csr: z
		.string()
		.startsWith("-----BEGIN CERTIFICATE REQUEST-----")
		.endsWith("-----END CERTIFICATE REQUEST-----"),
	bearer: z.string().startsWith("Bearer "),
});

type EnrollmentRequest = z.infer<typeof enrollmentSchema>;

@Controller("enrollment")
export class EnrollmentController {
	@Post()
	startEnrollment(@Body({ schema: enrollmentSchema }) enrollment: EnrollmentRequest) {}
}
