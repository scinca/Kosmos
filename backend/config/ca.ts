import app from "@adonisjs/core/services/app";
import env from "#start/env";

export default {
	certPath: app.makePath(env.get("CA_CERT_PATH", "certs/ca.crt")),
	keyPath: app.makePath(env.get("CA_KEY_PATH", "certs/ca.key")),
	validityDays: 45,
	clockSkewMs: 5 * 60 * 1000,
};
