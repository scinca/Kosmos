import { randomBytes } from "node:crypto";
import { readFile } from "node:fs/promises";
import { Injectable } from "@nestjs/common";
import { ConfigService } from "@nestjs/config";
import * as x509 from "@peculiar/x509";
import type { Environment } from "../config/configuration.js";

x509.cryptoProvider.set(crypto);

interface Ca {
	certPem: string;
	privateKey: CryptoKey;
}

@Injectable()
export class CaService {
	private ca?: Promise<Ca>;

	constructor(private readonly config: ConfigService<Environment, true>) {}

	private async load(): Promise<Ca> {
		const [certPem, keyPem] = await Promise.all([
			readFile(this.config.get("CA_CERT_PATH"), "utf-8"),
			readFile(this.config.get("CA_KEY_PATH"), "utf-8"),
		]);

		const privateKey = await crypto.subtle.importKey(
			"pkcs8",
			x509.PemConverter.decodeFirst(keyPem),
			{ name: "ML-DSA-44" },
			false,
			["sign"],
		);
		return { certPem, privateKey };
	}

	async getCa(): Promise<Ca> {
		this.ca ??= this.load().catch((err) => {
			this.ca = undefined;
			throw err;
		});
		return this.ca;
	}

	private parseCsr(csrDer: Buffer): x509.Pkcs10CertificateRequest {
		return new x509.Pkcs10CertificateRequest(new Uint8Array(csrDer).buffer);
	}

	async isValidCsr(csrDer: Buffer): Promise<boolean> {
		try {
			const csr = this.parseCsr(csrDer);
			return await csr.verify();
		} catch {
			return false;
		}
	}

	async signCsr(csrDer: Buffer, deviceId: string): Promise<Buffer> {
		const { certPem, privateKey } = await this.getCa();

		const csr = this.parseCsr(csrDer);
		if (!(await csr.verify())) {
			throw new Error("CSR invalid");
		}

		const caCert = new x509.X509Certificate(certPem);
		const now = Date.now();

		if (now < caCert.notBefore.getTime() || now >= caCert.notAfter.getTime()) {
			throw new Error("cert invalid");
		}

		const serial = randomBytes(16);
		serial[0] = (serial[0] & 0x7f) | 0x40;

		const clockSkewMs = this.config.get<number>("CLOCK_SKEW_MS");
		const validityDays = this.config.get<number>("VALIDITY_DAYS");

		const cert = await x509.X509CertificateGenerator.create({
			serialNumber: serial.toString("hex"),
			subject: [{ CN: [deviceId] }],
			issuer: caCert.subjectName,
			notBefore: new Date(now - clockSkewMs),
			notAfter: new Date(
				Math.min(now + validityDays * 86_400_000, caCert.notAfter.getTime()),
			),
			publicKey: csr.publicKey,
			signingKey: privateKey,
			signingAlgorithm: { name: "ML-DSA-44" },
			extensions: [
				new x509.BasicConstraintsExtension(false, undefined, false),
				new x509.KeyUsagesExtension(x509.KeyUsageFlags.digitalSignature, true),
				new x509.ExtendedKeyUsageExtension([x509.ExtendedKeyUsage.clientAuth]),
				await x509.SubjectKeyIdentifierExtension.create(csr.publicKey),
				await x509.AuthorityKeyIdentifierExtension.create(caCert),
			],
		});
		return Buffer.from(cert.rawData);
	}
}
