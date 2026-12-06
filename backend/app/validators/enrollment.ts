import vine from "@vinejs/vine";

const CSR_PEM =
	/^\s*-----BEGIN CERTIFICATE (?:SIGNING )?REQUEST-----[A-Za-z0-9+/=\s]+-----END CERTIFICATE (?:SIGNING )?REQUEST-----\s*$/;

export const enrollDeviceValidator = vine.create({
	csr: vine.string().maxLength(4096).regex(CSR_PEM),
});
