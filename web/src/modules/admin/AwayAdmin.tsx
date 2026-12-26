import { Group, Stack, Switch } from '@mantine/core';
import { whenWords } from '@/lib/dates';
import type { Away } from '@/lib/wire';
import { Panel, Text } from '@/shared/ds';
import { useAway, useSession, useSetAway } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';

/**
Away, at the top of Household: on, every wall shows only the clock. Turning
it off here asks for a parent's PIN like the walls do.
*/
export function AwayAdmin() {
  const away = useAway();
  return (
    <QueryState query={away} errorTitle="Could not load away">
      {(state) => <AwaySwitch state={state} />}
    </QueryState>
  );
}

function AwaySwitch({ state }: { state: Away }) {
  const change = useSetAway();
  const timezone = useSession().data?.timezone ?? '';
  const since = state.since === undefined ? undefined : whenWords(state.since, timezone);
  const said = [since && `Since ${since}`, state.by && `by ${state.by.name}`]
    .filter(Boolean)
    .join(' ');
  return (
    <Panel p="md">
      <Group justify="space-between" wrap="nowrap">
        <Stack gap={0}>
          <Text kind="label">Away</Text>
          <Text tone="quiet">{state.away ? said || 'On' : 'Every wall shows only the clock'}</Text>
        </Stack>
        <Switch
          aria-label="Away"
          checked={state.away}
          disabled={change.isPending}
          onChange={(event) => {
            change.mutate(event.currentTarget.checked);
          }}
        />
      </Group>
    </Panel>
  );
}
