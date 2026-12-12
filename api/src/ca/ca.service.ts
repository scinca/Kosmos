import { Injectable } from "@nestjs/common";
import * as x509 from "@peculiar/x509";
import { readFile } from "node:fs/promises";

x509.cryptoProvider.set(crypto);

interface Ca {
	certPem: string;
	privateKey: CryptoKey;
}

@Injectable()
export class CaService {
	#ca?: Promise<Ca>;

	async #load(): Promise<Ca> {
		const [certPem, keyPem] = await Promise.all([
			readFile("path", "utf-8"),
			readFile("path", "utf-8"),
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

	async isValidCsr(csrPem: string): Promise<boolean> {
		try {
			const csr = new x509.Pkcs10CertificateRequest(csrPem);
			return csr.publicKey.algorithm.name === "Ed25519" && (await csr.verify());
		} catch {
			return false;
		}
	}
}
