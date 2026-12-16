import { Group, Stack } from '@mantine/core';
import { IconRefresh } from '@tabler/icons-react';
import { Button, Icon, Panel, Text, Title } from '@/shared/ds';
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
          leftSection={<Icon of={IconRefresh} size="sm" />}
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
          <Panel kind="outlined" p="md">
            <Stack gap="xs">
              <Group justify="space-between">
                <Text kind="strong">API</Text>
                <Text>{status === 'ok' ? 'Running' : 'Degraded'}</Text>
              </Group>
              <Group justify="space-between">
                <Text kind="strong">Database</Text>
                <Text>{database}</Text>
              </Group>
              <Group justify="space-between">
                <Text kind="strong">Version</Text>
                <Text>{version}</Text>
              </Group>
            </Stack>
          </Panel>
        )}
      </QueryState>
    </Stack>
  );
}
