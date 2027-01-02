import { Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import {
  IconCheck,
  IconHome,
  IconMap2,
  IconPlayerPause,
  IconPlayerPlay,
  IconVacuumCleaner,
} from '@tabler/icons-react';
import type { HouseVacuum, HouseVacuumRoom, HouseVacuumRun } from '@/lib/wire';
import { Button, FailCallout, Icon, Panel, PopOut, Text } from '@/shared/ds';
import { NeedsPin } from './NeedsPin';
import { VacuumMap } from './VacuumMap';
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
  onClean: (roomIds: string[]) => void;
}

/**
The states a room clean can be asked in.
*/
const roomStates = new Set<VacuumState>(['docked', 'idle', 'paused', 'error']);

/**
Names as a sentence: "Kitchen", "Kitchen and Hall", "Kitchen, Hall and Den".
*/
function nameList(names: readonly string[]) {
  const last = names.at(-1) ?? '';
  return names.length === 1 ? last : `${names.slice(0, -1).join(', ')} and ${last}`;
}

/**
The Rooms pop-out: the house's own areas as big chips to tap, and one button
that says how many will be cleaned.
*/
function RoomsPopOut({
  vacuum,
  rooms,
  isBusy,
  isOpen,
  onClose,
  onClean,
}: {
  vacuum: HouseVacuum;
  rooms: readonly HouseVacuumRoom[];
  isBusy: boolean;
  isOpen: boolean;
  onClose: () => void;
  onClean: (roomIds: string[]) => void;
}) {
  const [picked, setPicked] = useState<readonly string[]>([]);
  const count = picked.length;
  return (
    <PopOut isOpen={isOpen} onClose={onClose} title="Rooms">
      <Stack gap="md">
        {isOpen && vacuum.hasMap ? <VacuumMap id={vacuum.id} name={vacuum.name} /> : null}
        <Group gap="xs">
          {rooms.map((room) => {
            const isPicked = picked.includes(room.id);
            return (
              <Button
                key={room.id}
                size="lg"
                kind={isPicked ? 'primary' : 'quiet'}
                aria-pressed={isPicked}
                mih="var(--wall-touch)"
                leftSection={isPicked ? <Icon of={IconCheck} size="sm" /> : null}
                onClick={() => {
                  setPicked(
                    isPicked ? picked.filter((id) => id !== room.id) : [...picked, room.id],
                  );
                }}
              >
                {room.name}
              </Button>
            );
          })}
        </Group>
        <Button
          size="lg"
          w="100%"
          mih="var(--wall-touch)"
          disabled={count === 0 || isBusy}
          onClick={() => {
            onClean([...picked]);
            setPicked([]);
            onClose();
          }}
        >
          {count === 0 ? 'Pick rooms' : `Clean ${String(count)} ${count === 1 ? 'room' : 'rooms'}`}
        </Button>
      </Stack>
    </PopOut>
  );
}

/**
One vacuum: what it is doing, its battery, and the three buttons. Only the
button that fits the state is strong; one that does nothing now is plain.
*/
export function VacuumCard({ vacuum, isBusy, refusal, onRun, onClean }: VacuumCardProperties) {
  const [isPicking, setIsPicking] = useState(false);
  const rooms = vacuum.rooms ?? [];
  const cleaning = vacuum.cleaningRooms ?? [];
  const hasBattery = vacuum.batteryPercent !== undefined && vacuum.state !== 'unreachable';
  const battery = hasBattery ? `Battery ${String(vacuum.batteryPercent)}%` : undefined;
  const underWords = cleaning.length > 0 ? nameList(cleaning) : battery;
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
            {underWords ? (
              <Text size="md" tone="quiet">
                {underWords}
              </Text>
            ) : null}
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
        {rooms.length > 0 ? (
          <Button
            size="md"
            w="100%"
            px="xs"
            mih="var(--wall-touch)"
            kind="quiet"
            className={classes['button']}
            disabled={!roomStates.has(vacuum.state) || isBusy}
            leftSection={<Icon of={IconMap2} size="sm" />}
            onClick={() => {
              setIsPicking(true);
            }}
          >
            Rooms
          </Button>
        ) : null}
      </SimpleGrid>
      {rooms.length > 0 ? (
        <RoomsPopOut
          vacuum={vacuum}
          rooms={rooms}
          isBusy={isBusy}
          isOpen={isPicking}
          onClose={() => {
            setIsPicking(false);
          }}
          onClean={onClean}
        />
      ) : null}
    </Stack>
  );
}
