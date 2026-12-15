import { Card, Group, Stack, Text, Title } from '@mantine/core';
import { IconRefresh } from '@tabler/icons-react';
import { Button } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useHealth } from './useHealth';

/**
The one page of the skeleton: what the API says about itself. It stands in
until the wall and Admin shells land.
*/
export function StatusPage() {
  const health = useHealth();

  return (
    <Stack maw={720} mx="auto">
      <Group justify="space-between">
        <Title order={2}>Home dashboard</Title>
        <Button
          kind="soft"
          leftSection={<IconRefresh size={16} />}
          loading={health.isFetching}
          onClick={() => {
            void health.refetch();
          }}
        >
          Check again
        </Button>
      </Group>
      <QueryState query={health} errorTitle="Could not reach the API">
        {({ status, version, database }) => (
          <Card withBorder padding="md">
            <Stack gap="xs">
              <Group justify="space-between">
                <Text fw={600}>API</Text>
                <Text>{status === 'ok' ? 'Running' : 'Degraded'}</Text>
              </Group>
              <Group justify="space-between">
                <Text fw={600}>Database</Text>
                <Text>{database}</Text>
              </Group>
              <Group justify="space-between">
                <Text fw={600}>Version</Text>
                <Text>{version}</Text>
              </Group>
            </Stack>
          </Card>
        )}
      </QueryState>
    </Stack>
  );
}
