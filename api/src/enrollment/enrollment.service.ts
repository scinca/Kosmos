import { createHash, randomBytes, randomUUID } from "node:crypto";
import type { Database } from "@db/database.js";
import { devices, enrollmentTokens } from "@db/schema.js";
import {
	BadRequestException,
	Injectable,
	UnauthorizedException,
} from "@nestjs/common";
import { InjectDrizzle } from "@nestjs/drizzle";
import { eq } from "drizzle-orm";
import type { CaService } from "../ca/ca.service.js";

@Injectable()
export class EnrollmentService {
	constructor(
		@InjectDrizzle() private readonly db: Database,
		private readonly caService: CaService,
	) {}

	async issueToken(): Promise<{ deviceId: string; token: string }> {
		const deviceId = randomUUID();
		const token = randomBytes(32).toString("base64url");
		const tokenHash = createHash("sha256").update(token).digest("hex");

		await this.db.transaction(async (tx) => {
			await tx.insert(devices).values({ id: deviceId, name: deviceId });
			await tx.insert(enrollmentTokens).values({
				id: randomUUID(),
				tokenHash,
				deviceId,
			});
		});

		return { deviceId, token };
	}

	async enroll(token: string, csr: string): Promise<string> {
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
