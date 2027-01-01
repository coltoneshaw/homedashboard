import { SimpleGrid, Stack } from '@mantine/core';
import { IconHome, IconPlayerPause, IconPlayerPlay } from '@tabler/icons-react';
import { Button, FailCallout, Icon, Text } from '@/shared/ds';
import { NeedsPin } from './NeedsPin';
import classes from './VacuumCard.module.css';

/**
What Home Assistant last said a vacuum is doing.
*/
export type VacuumState =
  | 'docked'
  | 'cleaning'
  | 'paused'
  | 'returning'
  | 'idle'
  | 'error'
  | 'unreachable';

/**
What the card draws of one vacuum.
*/
export interface VacuumView {
  id: string;
  name: string;
  state: VacuumState;
  batteryPercent?: number | undefined;
  needsPin: boolean;
}

/**
What a vacuum can be asked to do.
*/
export type VacuumAction = 'start' | 'pause' | 'home';

/**
The state in one or two words.
*/
export const stateWords: Record<VacuumState, string> = {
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
const fits: Record<VacuumState, { main: VacuumAction | undefined; ok: readonly VacuumAction[] }> =
  {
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
  vacuum: VacuumView;
  isBusy: boolean;
  refusal?: string | undefined;
  onRun: (action: VacuumAction) => void;
}

/**
One vacuum: what it is doing, its battery, and the three buttons. Only the
button that fits the state is strong; one that does nothing now is plain.
*/
export function VacuumCard({ vacuum, isBusy, refusal, onRun }: VacuumCardProperties) {
  const fit = fits[vacuum.state];
  return (
    <Stack gap="sm" flex={1}>
      <FailCallout error={refusal} />
      <Stack gap={2}>
        <Text kind="strong" tone={vacuum.state === 'error' ? 'attention' : 'plain'}>
          {stateWords[vacuum.state]}
          {vacuum.needsPin ? <NeedsPin /> : null}
        </Text>
        {vacuum.state === 'error' ? <Text tone="attention">Needs a look</Text> : null}
        {vacuum.batteryPercent === undefined || vacuum.state === 'unreachable' ? null : (
          <Text tone="quiet">Battery {String(vacuum.batteryPercent)}%</Text>
        )}
      </Stack>
      <SimpleGrid cols={2} spacing="xs">
        {buttons.map(({ action, label, icon }) => (
          <Button
            key={action}
            kind={fit.main === action ? 'primary' : 'quiet'}
            className={classes.button}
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
