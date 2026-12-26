import { Stack } from '@mantine/core';
import { IconCheck, IconMinus, IconPlus } from '@tabler/icons-react';
import { useState } from 'react';
import type { FitnessSession } from '@/lib/wire';
import { IconButton, ListRow, Panel, pick, Text } from '@/shared/ds';
import { clockOfSeconds, milesText } from './fitnessWords';
import classes from './RunCard.module.css';
import { useChangeSessionSet } from './useFitnessSessions';

const SECONDS_STEP = 30;
const MILES_STEP = 5;
const MAX_SECONDS = 86_400;
const MAX_HUNDREDTHS = 10_000;

interface Run {
  seconds: number;
  hundredthMiles: number;
  done: boolean;
}

/**
A run in progress is one card: its time and miles come from the plan, the
person checks or changes them, and Finish saves it.
*/
export function RunCard({ session }: { session: FitnessSession }) {
  const set = session.lifts[0]?.sets[0];
  const change = useChangeSessionSet();
  const [run, setRun] = useState<Run>({
    seconds: set?.seconds ?? 0,
    hundredthMiles: set?.hundredthMiles ?? 0,
    done: set?.done ?? false,
  });
  if (!set) return null;
  const save = (next: Run) => {
    setRun(next);
    change.mutate({ id: session.id, n: set.n, set: { ...next, tenths: 0 } });
  };
  return (
    <Panel kind="surface" p="md" component="section" aria-label={session.title}>
      <Stack gap="sm">
        <ListRow
          name={session.title}
          secondLine={`${milesText(run.hundredthMiles)} mi in ${clockOfSeconds(run.seconds)}`}
          value={
            <IconButton
              kind={run.done ? 'primary' : 'quiet'}
              label={run.done ? 'Done' : 'Mark done'}
              icon={IconCheck}
              isTouchSized
              onClick={() => {
                save({ ...run, done: !run.done });
              }}
            />
          }
        />
        <Stepper
          label="Time"
          value={clockOfSeconds(run.seconds)}
          canDown={run.seconds > SECONDS_STEP}
          canUp={run.seconds + SECONDS_STEP <= MAX_SECONDS}
          onStep={(by) => {
            save({ ...run, seconds: run.seconds + by * SECONDS_STEP });
          }}
        />
        <Stepper
          label="Miles"
          value={milesText(run.hundredthMiles)}
          canDown={run.hundredthMiles > MILES_STEP}
          canUp={run.hundredthMiles + MILES_STEP <= MAX_HUNDREDTHS}
          onStep={(by) => {
            save({ ...run, hundredthMiles: run.hundredthMiles + by * MILES_STEP });
          }}
        />
      </Stack>
    </Panel>
  );
}

function Stepper({
  label,
  value,
  canDown,
  canUp,
  onStep,
}: {
  label: string;
  value: string;
  canDown: boolean;
  canUp: boolean;
  onStep: (by: number) => void;
}) {
  const what = label.toLowerCase();
  return (
    <div className={pick(classes, 'row')}>
      <Text tone="quiet">{label}</Text>
      <IconButton
        kind="quiet"
        label={`Less ${what}`}
        icon={IconMinus}
        isTouchSized
        disabled={!canDown}
        onClick={() => {
          onStep(-1);
        }}
      />
      <span className={pick(classes, 'value')} aria-label={`${label} ${value}`}>
        {value}
      </span>
      <IconButton
        kind="quiet"
        label={`More ${what}`}
        icon={IconPlus}
        isTouchSized
        disabled={!canUp}
        onClick={() => {
          onStep(1);
        }}
      />
    </div>
  );
}
