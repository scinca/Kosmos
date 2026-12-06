import { Exception } from "@adonisjs/core/exceptions";

export default class EnrollmentException extends Exception {
	static invalidCsr() {
		return new EnrollmentException("Invalid Csr", {
			status: 400,
			code: "E_INVALID_CSR",
		});
	}

	static invalidToken() {
		return new EnrollmentException("Invalid token", {
			status: 401,
			code: "E_INVALID_TOKEN",
		});
	}
}
