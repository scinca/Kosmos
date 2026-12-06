import { readFile } from "node:fs/promises";
import * as x509 from "@peculiar/x509";
import config from "#config/ca";

x509.cryptoProvider.set(crypto);

interface Ca {
	certPem: string;
	privateKey: CryptoKey;
}

export default class CaService {
	#ca?: Promise<Ca>;

	/** Lazily loads and caches CA. */
	getCa(): Promise<Ca> {
		this.#ca ??= this.#load().catch((err) => {
			this.#ca = undefined;
			throw err;
		});
		return this.#ca;
	}

	async #load(): Promise<Ca> {
		const [certPem, keyPem] = await Promise.all([
			readFile(config.certPath, "utf8"),
			readFile(config.keyPath, "utf8"),
		]);

		const privateKey = await crypto.subtle.importKey(
			"pkcs8",
			x509.PemConverter.decodeFirst(keyPem),
			{ name: "Ed25519" },
			false,
			["sign"],
		);
		return { certPem, privateKey };
	}

	async isValidCsr(pem: string): Promise<boolean> {
		try {
			const csr = new x509.Pkcs10CertificateRequest(pem);
			return csr.publicKey.algorithm.name === "Ed25519" && (await csr.verify());
		} catch {
			return false;
		}
	}
}
