import { createFileRoute, redirect } from "@tanstack/react-router";
import { createServerFn } from "@tanstack/react-start";
import Dashboard from "#/components/Dashboard";

export const Route = createFileRoute("/_authed")({
	beforeLoad: async ({ location }) => {
		const user = await getUser();
		if (!user) {
			throw redirect({ to: "/login", search: { redirect: location.href } });
		}
	},
	component: Dashboard,
});

const getUser = createServerFn({ method: "GET" }).handler(async () => true); // temporary, replace with proper auth.
