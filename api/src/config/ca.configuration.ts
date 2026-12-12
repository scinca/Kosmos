import { registerAs } from "@nestjs/config";

export default registerAs("ca", () => ({
	certPath: process.env.CA_CERT_PATH ?? "./certs/ca.crt",
	keyPath: process.env.CA_KEY_PATH ?? "./ca.key",
}));
