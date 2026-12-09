import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_authenticated/policies")({
	component: RouteComponent,
});

function RouteComponent() {
	return <div>Hello "/_authenticated/policies"!</div>;
}
