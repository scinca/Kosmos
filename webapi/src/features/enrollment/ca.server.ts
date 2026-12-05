import "reflect-metadata"; // needs to be first
import { randomBytes } from "node:crypto";
import { readFile } from "node:fs/promises";
import {resolve} from "node:path"
import * as x509 from "@peculiar/x509";

x509.cryptoProvider.set(crypto);

interface Ca {
	certPem: string;
	privateKey: CryptoKey;
}

const CERT_PATH = resolve(process.env.CA_CERT_PATH ?? "certs/ca.crt");
const KEY_PATH = resolve(process.env.CA_KEY_PATH ?? "certs/ca.key");


export async function loadCa(): Promise<Ca> {
	const [certPem, keyPem] = await Promise.all([
		readFile(CERT_PATH, "utf8"),
		readFile(KEY_PATH, "utf8"),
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

const VALIDITY_DAYS = 45;
const CLOCK_SKEW_MS = 5 * 60 * 1000;

// signDeviceCsr is used to get the CSR from the client and returns a signed certificate.
export async function signDeviceCsr(
	csrPem: string,
	deviceId: string,
	caCertPem: string,
	caPrivateKey: CryptoKey,
): Promise<string> {
	const csr = new x509.Pkcs10CertificateRequest(csrPem);
	if (!(await csr.verify())) {
		throw new Error("Invalid CSR signature");
	}

	const caCert = new x509.X509Certificate(caCertPem);
	const now = Date.now();
	if (now < caCert.notBefore.getTime() || now >= caCert.notAfter.getTime()) {
		throw new Error("CA certificate is not currently valid");
	}

	const notBefore = new Date(now - CLOCK_SKEW_MS);
	const notAfter = new Date(
		Math.min(now + VALIDITY_DAYS * 86_400_000, caCert.notAfter.getTime()),
	);

	const serial = randomBytes(16);
	serial[0] = (serial[0] & 0x7f) | 0x40;

	const deviceCert = await x509.X509CertificateGenerator.create({
		serialNumber: serial.toString("hex"),
		subject: [{ CN: [deviceId] }],
		issuer: caCert.subjectName,
		notAfter: notAfter,
		notBefore: notBefore,
		publicKey: csr.publicKey,
		signingKey: caPrivateKey,
		signingAlgorithm: { name: "Ed25519" },
		extensions: [
			new x509.BasicConstraintsExtension(false, undefined, true),
			new x509.KeyUsagesExtension(x509.KeyUsageFlags.digitalSignature, true),
			new x509.ExtendedKeyUsageExtension([x509.ExtendedKeyUsage.clientAuth]),
			await x509.SubjectKeyIdentifierExtension.create(csr.publicKey),
			await x509.AuthorityKeyIdentifierExtension.create(caCert),
		],
	});
	return deviceCert.toString("pem");
}

export async function isValidCsr(pem: string): Promise<boolean> {
	try {
		const csr = new x509.Pkcs10CertificateRequest(pem);
		return csr.publicKey.algorithm.name === "Ed25519" && (await csr.verify());
	} catch {
		return false;
	}
}
