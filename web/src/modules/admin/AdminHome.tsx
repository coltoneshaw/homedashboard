import { Group, SimpleGrid, Stack } from '@mantine/core';
import { IconAlertTriangle, IconCircleCheck } from '@tabler/icons-react';
import { Link } from 'react-router';
import { Badge, Button, Icon, Panel, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useAdminHome } from './useAdminHome';
import type { Need } from './useAdminHome';
import classes from './AdminHome.module.css';

function NeedRow({ need }: { need: Need }) {
  return (
    <Group className={classes['row']} gap="sm" wrap="nowrap">
      <Icon
        of={IconAlertTriangle}
        size="md"
        tone={need.weight === 'quiet' ? 'quiet' : 'attention'}
      />
      <Text
        kind="strong"
        tone={need.weight === 'urgent' ? 'urgent' : 'plain'}
        flex={1}
        lineClamp={2}
      >
        {need.words}
      </Text>
      <Button kind="soft" component={Link} to={need.to}>
        {need.action}
      </Button>
    </Group>
  );
}

/**
The first page of Admin: what needs a parent now, then how the system is.
The sections are in the menu beside it.
*/
export function AdminHome() {
  const { needs, health, healthLines } = useAdminHome();
  return (
    <Stack gap="xl" maw={1100}>
      <Title order={2}>Admin</Title>
      <Stack gap="xs">
        <Group gap="sm">
          <Title order={3}>Needs you</Title>
          {needs.length > 0 ? <Badge tone="attention">{needs.length}</Badge> : null}
        </Group>
        <Panel kind="outlined" p={0}>
          {needs.length === 0 ? (
            <Group className={classes['row']} gap="sm">
              <Icon of={IconCircleCheck} size="md" tone="active" />
              <Text>Nothing needs you.</Text>
            </Group>
          ) : (
            needs.map((need) => <NeedRow key={need.key} need={need} />)
          )}
        </Panel>
      </Stack>
      <Stack gap="xs">
        <Title order={3}>Health</Title>
        <QueryState query={health} errorTitle="Could not reach the server">
          {(said) => (
            <SimpleGrid cols={{ base: 2, md: 4 }} spacing="sm">
              {healthLines(said).map((line) => (
                <Panel key={line.name} kind="outlined" p="md" aria-label={line.name}>
                  <Text kind="label" tone="quiet">
                    {line.name}
                  </Text>
                  <Group gap="xs" wrap="nowrap">
                    <Icon
                      of={line.isFine ? IconCircleCheck : IconAlertTriangle}
                      size="sm"
                      tone={line.isFine ? 'active' : 'attention'}
                    />
                    <Text kind="strong" size="lg">
                      {line.state}
                    </Text>
                  </Group>
                  <Text size="sm" tone="quiet">
                    {line.detail}
                  </Text>
                </Panel>
              ))}
            </SimpleGrid>
          )}
        </QueryState>
      </Stack>
    </Stack>
  );
}
