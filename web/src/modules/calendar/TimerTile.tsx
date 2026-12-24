import { Group, SimpleGrid, Stack } from '@mantine/core';
import { IconAlarm, IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import { WidgetTile } from '@/shared/board';
import {
  Button,
  Dialog,
  fitToScreen,
  Icon,
  NumberField,
  soundBasis,
  soundSize,
  Text,
} from '@/shared/ds';
import {
  clockOf,
  CountdownRing,
  isRinging,
  leftOn,
  timerActions,
  useTick,
  useTimers,
} from '@/shared/sounds';
import type { Timer } from '@/shared/sounds';

const presets = [
  [1, 'Quick one'],
  [5, 'Tea'],
  [10, 'Eggs'],
  [15, 'Pasta'],
  [30, 'Homework'],
  [45, 'Screen time'],
] as const;

const display = 'var(--mantine-font-family-headings)';

function Big({ children, size }: { children: string; size: number }) {
  return (
    <Text
      kind="strong"
      style={{ fontFamily: display, fontSize: fitToScreen(size, 0.3), lineHeight: 1 }}
    >
      {children}
    </Text>
  );
}

/**
One running timer: ring, name, Pause, +1 min, Cancel. The same card for
every timer, all the same size.
*/
function TimerCard({ timer, now }: { timer: Timer; now: number }) {
  const left = leftOn(timer, now);
  const isPaused = timer.pausedLeft !== undefined;
  return (
    <Group wrap="wrap" gap="md" align="center" role="group" aria-label={`Timer ${timer.name}`}>
      <CountdownRing
        left={clockOf(left)}
        share={left / timer.totalMs}
        label={timer.name}
        size={soundSize.ring}
      />
      <Stack gap="xs" style={{ flex: soundBasis.action, minWidth: 0 }}>
        <Text kind="strong" size="xl">
          {timer.name}
        </Text>
        <Group gap="xs">
          <Button
            kind="quiet"
            aria-label={`${isPaused ? 'Resume' : 'Pause'} ${timer.name}`}
            onClick={() => {
              if (isPaused) timerActions.resume(timer.id);
              else timerActions.pause(timer.id);
            }}
          >
            {isPaused ? 'Resume' : 'Pause'}
          </Button>
          <Button
            kind="soft"
            aria-label={`Add a minute to ${timer.name}`}
            onClick={() => {
              timerActions.addMinute(timer.id);
            }}
          >
            +1 min
          </Button>
          <Button
            kind="soft-danger"
            aria-label={`Cancel ${timer.name}`}
            onClick={() => {
              timerActions.remove(timer.id);
            }}
          >
            Cancel
          </Button>
        </Group>
      </Stack>
    </Group>
  );
}

function Presets({ onStart }: { onStart: (minutes: number, name: string) => void }) {
  const [isOwn, setIsOwn] = useState(false);
  const [own, setOwn] = useState<number | string>(20);
  const minutes = typeof own === 'number' ? own : Number(own);
  return (
    <Stack gap="lg" h="100%">
      <SimpleGrid cols={3} spacing="lg" verticalSpacing="lg" style={{ flex: 1 }}>
        {presets.map(([m, what]) => (
          <Button
            key={m}
            kind="soft"
            size="xl"
            h="100%"
            style={{ padding: 0, minHeight: fitToScreen(soundSize.preset, 0.5) }}
            aria-label={`${String(m)} minutes, ${what}`}
            onClick={() => {
              onStart(m, what === 'Quick one' ? `${String(m)} min` : what);
            }}
          >
            <Stack gap="xs" align="center">
              <Group gap="xs" align="baseline" wrap="nowrap">
                <Big size={soundSize.time}>{String(m)}</Big>
                <Text kind="strong" size="lg">
                  min
                </Text>
              </Group>
              <Text tone="quiet" size="sm">
                {what}
              </Text>
            </Stack>
          </Button>
        ))}
      </SimpleGrid>
      <Button
        kind="primary"
        size="xl"
        fullWidth
        leftSection={<Icon of={IconPlus} />}
        onClick={() => {
          setIsOwn(true);
        }}
      >
        Set your own time
      </Button>
      <Dialog
        opened={isOwn}
        onClose={() => {
          setIsOwn(false);
        }}
        title="Set your own time"
      >
        <Stack gap="md">
          <NumberField
            label="Minutes"
            min={1}
            max={600}
            allowDecimal={false}
            value={own}
            onChange={setOwn}
          />
          <Button
            kind="primary"
            disabled={!(minutes >= 1)}
            onClick={() => {
              onStart(minutes, `${String(minutes)} min`);
              setIsOwn(false);
            }}
          >
            Start
          </Button>
        </Stack>
      </Dialog>
    </Stack>
  );
}

/**
The timer tile: buttons to start one, a card for each that is running, and
the dark alarm view when one runs out. Timers live in this browser and
survive a reload; nothing goes to the server.
*/
export function TimerTile() {
  const timers = useTimers();
  const now = useTick(timers.length > 0);
  const [isAdding, setIsAdding] = useState(false);
  const ringing = timers.find((timer) => isRinging(timer, now));

  if (ringing) {
    return (
      <WidgetTile label="Timer" emphasis="alarm">
        <Stack gap="md" align="center" justify="center" h="100%" role="alert">
          <Group gap="sm">
            <Icon of={IconAlarm} tone="attention" />
            <Text kind="strong" size="xl">
              {ringing.name} is done
            </Text>
          </Group>
          <Big size={soundSize.time}>0:00</Big>
          <Button
            kind="danger"
            size="lg"
            onClick={() => {
              timerActions.remove(ringing.id);
            }}
          >
            Stop alarm
          </Button>
        </Stack>
      </WidgetTile>
    );
  }
  if (isAdding || timers.length === 0) {
    return (
      <WidgetTile label="Timer" hint="Tap a time to start it">
        <Presets
          onStart={(minutes, name) => {
            timerActions.start(name, minutes);
            setIsAdding(false);
          }}
        />
      </WidgetTile>
    );
  }
  return (
    <WidgetTile
      label="Timers"
      owner="family"
      hint={timers.length === 1 ? '1 running' : `${String(timers.length)} running`}
    >
      <Stack gap="md" h="100%" justify="center">
        {timers.map((timer) => (
          <TimerCard key={timer.id} timer={timer} now={now} />
        ))}
        <Button
          kind="primary"
          size="lg"
          fullWidth
          leftSection={<Icon of={IconPlus} />}
          onClick={() => {
            setIsAdding(true);
          }}
        >
          Add a timer
        </Button>
      </Stack>
    </WidgetTile>
  );
}

/**
What the gallery shows: a tile with the buttons, no timers running.
*/
export function TimerPreview() {
  return (
    <WidgetTile label="Timer" hint="Tap a time to start it">
      <Text>1, 5, 10, 15, 30 and 45 minutes, or your own.</Text>
    </WidgetTile>
  );
}
