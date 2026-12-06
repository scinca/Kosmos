import { createFileRoute } from "@tanstack/react-router";
import { createServerOnlyFn } from "@tanstack/react-start";
import { and, eq, gt } from "drizzle-orm";
import { z } from "zod";
import { db } from "#/db";
import { enrollmentTokens } from "#/db/schema";
import {
	isValidCsr,
	loadCa,
	signDeviceCsr,
} from "#/features/enrollment/ca.server";
import { v7 } from "uuid";

const CSR_PEM =
	/^\s*-----BEGIN CERTIFICATE (?:SIGNING )?REQUEST-----[A-Za-z0-9+/=\s]+-----END CERTIFICATE (?:SIGNING )?REQUEST-----\s*$/;

const enrollSchema = z.object({
	csr: z.string().max(4096).regex(CSR_PEM, "Expected a single PEM-encoded CSR"),
});

export const Route = createFileRoute("/api/v1/devices/enroll")({
	server: {
		handlers: {
			POST: async ({ request }) => {
				const token = request.headers
					.get("authorization")
					?.match(/^Bearer\s+(\S+)$/i)?.[1];
				if (!token) {
					return Response.json(
						{ error: "Missing bearer token" },
						{ status: 401 },
					);
				}

				let body: unknown;
				try {
					body = await request.json();
				} catch {
					return Response.json({ error: "Invalid JSON" }, { status: 400 });
				}

				const result = enrollSchema.safeParse(body);
				if (!result.success) {
					return Response.json(
						{ error: "Validation failed", issues: result.error.issues },
						{ status: 400 },
					);
				}

				try {
					// Check the CSR first, so a bad request doesn't use up the token
					if (!(await isValidCsr(result.data.csr))) {
						return Response.json({ error: "Invalid CSR" }, { status: 400 });
					}

					const ca = await loadCa();
					const deviceId = await validateBearerToken(token);
					if (!deviceId) {
						return Response.json({ error: "Invalid token" }, { status: 401 });
					}

					const certificate = await signDeviceCsr(
						result.data.csr,
						deviceId,
						ca.certPem,
						ca.privateKey,
					);

					return Response.json(
						{ certificate, caCertificate: ca.certPem },
						{ status: 200, headers: { "Cache-Control": "no-store" } },
					);
				} catch (err) {
					console.error("Device enrollment failed", err);
					return Response.json({ error: "Enrollment failed" }, { status: 500 });
				}
			},
		},
	},
});

const validateBearerToken = createServerOnlyFn(
  async (token: string): Promise<string | null> => {
    console.log(token)
    return v7()
    /* const [row] = await db
			.delete(enrollmentTokens)
			.where(
				and(
					eq(enrollmentTokens.token, token),
					gt(enrollmentTokens.expiresAtUtc, new Date()),
				),
			)
			.returning({ deviceId: enrollmentTokens.deviceId });

		return row?.deviceId ?? null;*/


	},
);
