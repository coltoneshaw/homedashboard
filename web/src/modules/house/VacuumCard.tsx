import { Group, SimpleGrid, Stack } from '@mantine/core';
import { IconHome, IconPlayerPause, IconPlayerPlay, IconVacuumCleaner } from '@tabler/icons-react';
import type { HouseVacuum, HouseVacuumRun } from '@/lib/wire';
import { Button, FailCallout, Icon, Panel, Text } from '@/shared/ds';
import { NeedsPin } from './NeedsPin';
import classes from './VacuumCard.module.css';

/**
What Home Assistant last said a vacuum is doing.
*/
export type VacuumState = HouseVacuum['state'];

/**
What a vacuum can be asked to do.
*/
export type VacuumAction = HouseVacuumRun['action'];

/**
The state in one or two words.
*/
const stateWords: Record<VacuumState, string> = {
  docked: 'Docked',
  cleaning: 'Cleaning',
  paused: 'Paused',
  returning: 'Going home',
  idle: 'Idle',
  error: 'Stuck',
  unreachable: 'Not reachable',
};

/**
For each state, which buttons can do something now and which one is the
main thing to do. The server takes any of the three in any state; this is
only what fits.
*/
const fits: Record<VacuumState, { main: VacuumAction | undefined; ok: readonly VacuumAction[] }> = {
  docked: { main: 'start', ok: ['start'] },
  idle: { main: 'start', ok: ['start', 'home'] },
  cleaning: { main: 'pause', ok: ['pause', 'home'] },
  paused: { main: 'start', ok: ['start', 'home'] },
  returning: { main: undefined, ok: ['start'] },
  error: { main: 'home', ok: ['start', 'home'] },
  unreachable: { main: undefined, ok: [] },
};

const buttons: readonly { action: VacuumAction; label: string; icon: typeof IconHome }[] = [
  { action: 'start', label: 'Start', icon: IconPlayerPlay },
  { action: 'pause', label: 'Pause', icon: IconPlayerPause },
  { action: 'home', label: 'Send home', icon: IconHome },
];

interface VacuumCardProperties {
  vacuum: HouseVacuum;
  isBusy: boolean;
  refusal?: string | undefined;
  onRun: (action: VacuumAction) => void;
}

/**
One vacuum: what it is doing, its battery, and the three buttons. Only the
button that fits the state is strong; one that does nothing now is plain.
*/
export function VacuumCard({ vacuum, isBusy, refusal, onRun }: VacuumCardProperties) {
  // The server may one day send a state this screen does not know: its own word, no button.
  const known: Partial<Record<string, (typeof fits)[VacuumState]>> = fits;
  const fit = known[vacuum.state] ?? { main: undefined, ok: [] };
  const wordsOf: Partial<Record<string, string>> = stateWords;
  const words = wordsOf[vacuum.state] ?? vacuum.state;
  return (
    <Stack gap="sm" flex={1}>
      <FailCallout error={refusal} />
      <Panel kind="lane" p="md">
        <Group wrap="nowrap" gap="md" align="center">
          <Icon
            of={IconVacuumCleaner}
            size="xl"
            tone={vacuum.state === 'error' ? 'attention' : 'inherit'}
          />
          <Stack gap={0} flex={1} miw={0}>
            <Text size="xl" kind="strong" tone={vacuum.state === 'error' ? 'attention' : 'plain'}>
              {words}
              {vacuum.needsPin ? <NeedsPin /> : null}
            </Text>
            {vacuum.state === 'error' ? (
              <Text size="md" tone="attention">
                Needs a look
              </Text>
            ) : null}
            {vacuum.batteryPercent === undefined || vacuum.state === 'unreachable' ? null : (
              <Text size="md" tone="quiet">
                Battery {String(vacuum.batteryPercent)}%
              </Text>
            )}
          </Stack>
        </Group>
      </Panel>
      <SimpleGrid cols={2} spacing="xs">
        {buttons.map(({ action, label, icon }) => (
          <Button
            key={action}
            size="md"
            w="100%"
            px="xs"
            mih="var(--wall-touch)"
            kind={fit.main === action ? 'primary' : 'quiet'}
            className={classes['button']}
            disabled={!fit.ok.includes(action) || isBusy}
            leftSection={<Icon of={icon} size="sm" />}
            onClick={() => {
              onRun(action);
            }}
          >
            {label}
          </Button>
        ))}
      </SimpleGrid>
    </Stack>
  );
}
