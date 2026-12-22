import { createHash, randomBytes, randomUUID, UUID } from "node:crypto";
import type { Database } from "@db/database.js";
import { devices, enrollmentTokens } from "@db/schema.js";
import {
	BadRequestException,
	Injectable,
	UnauthorizedException,
} from "@nestjs/common";
import { InjectDrizzle } from "@nestjs/drizzle";
import { eq } from "drizzle-orm";
import { CaService } from "../ca/ca.service.js";
import { ConfigService } from "@nestjs/config";
import { Environment } from "../config/configuration.js";

@Injectable()
export class EnrollmentService {
	constructor(
		@InjectDrizzle() private readonly db: Database,
    private readonly caService: CaService,
		private readonly config: ConfigService<Environment, true>,
	) {}

	async issueToken(deviceId: UUID): Promise<string> {
		const token = randomBytes(32).toString("base64url");
		const tokenHash = createHash("sha256").update(token).digest("hex");


		return token;
	}

	async enroll(token: string, csr: Buffer): Promise<Buffer> {
		if (!(await this.caService.isValidCsr(csr))) {
			throw new BadRequestException("Invalid certificate signing request");
		}

		const tokenHash = createHash("sha256").update(token).digest("hex");
		const [enrollment] = await this.db
			.delete(enrollmentTokens)
			.where(eq(enrollmentTokens.tokenHash, tokenHash)) // TODO: expiry
			.returning({ deviceId: enrollmentTokens.deviceId });

		if (!enrollment) {
			throw new UnauthorizedException(
				"Invalid or already used enrollment token",
			);
		}

		return this.caService.signCsr(csr, enrollment.deviceId);
	}
}
