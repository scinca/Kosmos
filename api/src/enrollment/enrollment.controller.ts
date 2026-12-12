import { Body, Controller, Headers, Post, UnauthorizedException } from "@nestjs/common";
import { z } from "zod";

const enrollmentSchema = z.object({
	csr: z
		.string()
		.startsWith("-----BEGIN CERTIFICATE REQUEST-----")
		.endsWith("-----END CERTIFICATE REQUEST-----"),
});

type EnrollmentRequest = z.infer<typeof enrollmentSchema>;

@Controller("enrollment")
export class EnrollmentController {
	@Post()
  startEnrollment(@Headers("authorization") authorizaton: string | undefined ,
    @Body({ schema: enrollmentSchema }) enrollment: EnrollmentRequest) {

    const token = authorizaton?.match(/^Bearer (.+)$/i)?.[1];
    if (!token) {
      throw new UnauthorizedException();
    }

	}
}
