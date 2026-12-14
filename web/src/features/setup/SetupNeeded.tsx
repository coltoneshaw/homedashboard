import { Center, Code, Stack, Text, Title } from '@mantine/core';

/**
What a browser sees before it has been enrolled as a device: nothing of the
family's, and how to set it up.
*/
export function SetupNeeded() {
  return (
    <Center h="100vh" p="md">
      <Stack align="center" gap="sm" maw={520}>
        <Title order={1} size="h2" ta="center">
          This screen is not set up
        </Title>
        <Text c="dimmed" ta="center">
          A parent can add it in Admin, under Devices and settings, and then open the link or scan
          the code it gives on this screen.
        </Text>
        <Text c="dimmed" ta="center" size="sm">
          For the very first screen, run <Code>homedashboard device add "Living room wall"</Code> on
          the server and open the link it prints.
        </Text>
      </Stack>
    </Center>
  );
}
