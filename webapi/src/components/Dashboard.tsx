import { AppShell } from "@mantine/core";
import { Outlet } from "@tanstack/react-router";
import { useState } from "react";
import Navigation from "./Navigation";

export default function Dashboard() {
  const [open, setOpen] = useState(true);

  return (
    <AppShell navbar={{ width: open ? 260 : 70, breakpoint: 0 }} padding="md">
      <AppShell.Navbar>
        <Navigation open={open} onToggle={() => setOpen((o) => !o)} />
      </AppShell.Navbar>
      <AppShell.Main>
        <Outlet />
      </AppShell.Main>
    </AppShell>
  );
}
