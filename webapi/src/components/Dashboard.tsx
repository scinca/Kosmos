import { AppShell, Title } from "@mantine/core";
import { Outlet } from "@tanstack/react-router";
import Navigation from "./Navigation";
import { useState } from "react";

export default function Dashboard() {
  const [open, setOpen] = useState(true)
  return (
      <AppShell
        navbar={{ width: open ? 220 : 60, breakpoint: 0 }}
        padding="md"
      >
        <AppShell.Header>
          <Title order={1}>Dashboard</Title>
        </AppShell.Header>
        <AppShell.Navbar>
          <Navigation open={open} onToggle={() => setOpen((o)=> !o)} />
        </AppShell.Navbar>
        <AppShell.Main>
          <Outlet />
        </AppShell.Main>
      </AppShell>

  )
}
