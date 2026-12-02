import { createFileRoute } from '@tanstack/react-router'

export const Route = createFileRoute('/_authed/')({ component: Home })
import { Title } from '@mantine/core';
function Home() {

  return (
    <>
      <Title order={2}>Home </Title>
    </>
  )
}
