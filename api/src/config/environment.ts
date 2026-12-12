import { z } from "zod";

export const environmentSchema = z.object({
	CONNECTION_STRING: z.string().min(1),
	PORT: z.coerce.number().int().min(1).max(65_535).default(3000),
	CA_CERT_PATH: z.string().min(1).default("./certs/ca.crt"),
	CA_KEY_PATH: z.string().min(1).default("./ca.key"),
});
