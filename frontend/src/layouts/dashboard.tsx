import { Outlet } from "@tanstack/react-router";

export function DashboardLayout() {
  return (
    <>
      <h1>Dashboard</h1>
      <Outlet />
    </>
  )
}
