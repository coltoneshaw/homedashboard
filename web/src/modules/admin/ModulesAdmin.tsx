import { Group, Paper, Stack, Switch, Text, Title } from '@mantine/core';
import { Badge, Callout } from '@/shared/ds';
import { useModuleSwitches, useSwitchModule } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';

/**
Admin, Modules: which parts of the dashboard this family has. A module that
is off leaves the dock, its pages do not open and its tiles are not drawn;
what it holds is kept for when it comes back.
*/
export function ModulesAdmin() {
  const switches = useModuleSwitches();
  const change = useSwitchModule();
  return (
    <Stack gap="md">
      <Stack gap={4}>
        <Title order={2}>Modules</Title>
        <Text c="dimmed">
          Switch off what this family does not use. It leaves the wall; nothing it holds is lost.
        </Text>
      </Stack>
      {change.error ? (
        <Callout kind="error" title="That did not change">
          {change.error.message}
        </Callout>
      ) : null}
      <QueryState query={switches} errorTitle="Could not load the modules">
        {(list) => (
          <Stack gap="xs">
            {list.modules.map((module) => (
              <Paper key={module.id} withBorder p="md">
                <Group justify="space-between" wrap="nowrap">
                  <Stack gap={2}>
                    <Group gap="xs">
                      <Text fw={700}>{module.name}</Text>
                      {module.isCore ? <Badge tone="plain">Always on</Badge> : null}
                    </Group>
                    <Text size="sm" c="dimmed">
                      {module.about}
                    </Text>
                  </Stack>
                  <Switch
                    aria-label={module.name}
                    checked={module.isEnabled}
                    disabled={module.isCore || change.isPending}
                    onChange={(event) => {
                      change.mutate({ id: module.id, isEnabled: event.currentTarget.checked });
                    }}
                  />
                </Group>
              </Paper>
            ))}
          </Stack>
        )}
      </QueryState>
    </Stack>
  );
}
