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

router.get("/", () => {
	return { hello: "world" };
});

router
	.group(() => {
		router
			.group(() => {
				router.post("enroll", [controllers.DeviceEnrollments, "enroll"]);
				// router.post("init", [controllers.DeviceEnrollments, "init"])
			})
			.prefix("devices")
			.as("devices");
	})
	.prefix("/api/v1");
