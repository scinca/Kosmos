import { Title } from "@mantine/core";
import { Outlet } from "@tanstack/react-router";

export default function Dashboard() {
  return (
    <>
        <Title order={1}>Dashboard</Title>
        <Outlet />
    </>
  )
}
