import { createFileRoute, redirect } from '@tanstack/react-router'
import { DashboardLayout } from '../layouts/dashboard';

export const Route = createFileRoute('/_authenticated')({
  beforeLoad: async () => {
    const user = getUser();
    if (!user) {
      throw redirect({to: "/login", }) // throw redirect({ to: '/login', search: { redirect: location.href } })
    }

  },
  component: DashboardLayout,
})

function getUser() {
  return true;
}
