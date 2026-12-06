import { readFile } from "node:fs/promises";
import * as x509 from "@peculiar/x509";
import config from "#config/ca";
import EnrollmentException from "#exceptions/enrollment";
import { randomBytes } from "node:crypto";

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

  async signDeviceCsr(CsrPem: string, deviceId: string): Promise<string>{
    const { certPem, privateKey } = await this.getCa()

    const csr = new x509.Pkcs10CertificateRequest(CsrPem)
    if (!await csr.verify()) throw EnrollmentException.invalidCsr()

    const caCert = new x509.X509Certificate(certPem)
    const now = Date.now()

    if (now < caCert.notBefore.getTime() || now >= caCert.notAfter.getTime()) {
      throw new Error("CA certificate not currently valid") // shouldn't happen
    }

    const serial = randomBytes(16)
    serial[0] = (serial[0] & 0x7f | 0x40)


    const cert = await x509.X509CertificateGenerator.create({
      serialNumber: serial.toString("hex"),
      subject: [{ CN: [deviceId] }],
      issuer: caCert.subjectName,
      notBefore: new Date(now - config.clockSkewMs),
      notAfter: new Date(Math.min(now + config.validityDays * 86_400_000), caCert.notAfter.getTime()),
      publicKey: csr.publicKey,
      signingKey: privateKey,
      signingAlgorithm: { name: "Ed25519" },
      extensions: [
        new x509.BasicConstraintsExtension(false, undefined, false),
        new x509.KeyUsagesExtension(x509.KeyUsageFlags.digitalSignature, true),
        new x509.ExtendedKeyUsageExtension([x509.ExtendedKeyUsage.clientAuth]),
        await x509.SubjectKeyIdentifierExtension.create(csr.publicKey),
        await x509.AuthorityKeyIdentifierExtension.create(caCert),
      ],
    });
    return cert.toString("pem")

  }
}
