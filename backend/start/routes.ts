/*
|--------------------------------------------------------------------------
| Routes file
|--------------------------------------------------------------------------
|
| The routes file is used for defining the HTTP routes.
|
*/

import router from "@adonisjs/core/services/router";
import { controllers } from "#generated/controllers";
import { middleware } from "#start/kernel";

router.get("/", () => {
	return { hello: "world" };
});

router
	.group(() => {
		router
			.group(() => {
				router.post("signup", [controllers.NewAccount, "store"]);
				router.post("login", [controllers.AccessTokens, "store"]);
			})
			.prefix("auth")
			.as("auth");

		router
			.group(() => {
				router.get("profile", [controllers.Profile, "show"]);
				router.post("logout", [controllers.AccessTokens, "destroy"]);
			})
			.prefix("account")
			.as("profile")
			.use(middleware.auth());

		router
			.group(() => {
				router.post("enroll", [controllers.DeviceEnrollments, "enroll"]);
				// router.post("init", [controllers.DeviceEnrollments, "init"])
			})
			.prefix("devices")
			.as("devices");
	})
	.prefix("/api/v1");
