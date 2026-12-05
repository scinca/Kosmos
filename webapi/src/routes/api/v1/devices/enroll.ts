import { createFileRoute } from "@tanstack/react-router";
import { z } from "zod";

const enrollSchema = z.object({
	csr: z.string(),
	bearerToken: z.string(),
});

export const Route = createFileRoute("/api/v1/devices/enroll")({
	server: {
		handlers: {
			POST: async ({ request }) => {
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
			},
		},
	},
});
