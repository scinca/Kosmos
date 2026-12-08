import { inject } from "@adonisjs/core";
import type { HttpContext } from "@adonisjs/core/http";
import EnrollmentException from "#exceptions/enrollment";
import type CaService from "#services/ca_service";
import type EnrollmentTokenService from "#services/enrollment_token_service";
import { enrollDeviceValidator } from "#validators/enrollment";

@inject()
export default class DeviceEnrollmentsController {
	constructor(
		protected ca: CaService,
		protected tokens: EnrollmentTokenService,
	) {}

	async enroll({ request, response }: HttpContext) {
		const token = request
			.header("authorization")
			?.match(/^Bearer\s+(\S+)$/i)?.[1];
		if (!token) throw EnrollmentException.invalidToken();

		const { csr } = await request.validateUsing(enrollDeviceValidator);

		if (!(await this.ca.isValidCsr(csr)))
			throw EnrollmentException.invalidCsr();

		const deviceId = await this.tokens.consume(token);
		if (!deviceId) throw EnrollmentException.invalidToken();

		const certificate = await this.ca.signDeviceCsr(csr, deviceId);
		const { certPem } = await this.ca.getCa();

		response.header("Cache-Control", "no-store");
		return { certificate, caCertificate: certPem };
	}
}
