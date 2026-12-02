import Dashboard from '#/components/Dashboard';
import { createFileRoute, redirect } from '@tanstack/react-router'

export const Route = createFileRoute('/_authed')({
  beforeLoad: async ({ location }) => {
    const user = getUser();
    if (!user) {
     throw redirect({ to: '/login', search: { redirect: location.href } })
    }
  },
  component: Dashboard,

})

function getUser(): boolean{
  return true; // currently a dummy. Should be replaced by auth0 or some...
}
