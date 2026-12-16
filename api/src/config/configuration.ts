import { z } from "zod";

export const environmentSchema = z.object({
	CONNECTION_STRING: z.string().min(1),
	PORT: z.coerce.number().int().min(1).max(65_535).default(3000),
	CA_CERT_PATH: z.string().min(1).default("./certs/ca.crt"),
	CA_KEY_PATH: z.string().min(1).default("./ca.key"),
	CLOCK_SKEW_MS: z.coerce.number().int().min(100).default(30_000),
  VALIDITY_DAYS: z.coerce.number().int().min(30).max(3650).default(45),
	TOKEN_EXPIRY_MINUTES: z.coerce.number().int().min(10).default(1440)
});

export type Environment = z.infer<typeof environmentSchema>;
