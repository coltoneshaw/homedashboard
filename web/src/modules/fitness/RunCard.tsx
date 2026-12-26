import { Stack, TextInput } from '@mantine/core';
import { IconCheck, IconMinus, IconPlus } from '@tabler/icons-react';
import { useEffect, useRef, useState } from 'react';
import type { FitnessSession } from '@/lib/wire';
import { IconButton, ListRow, Panel, pick, Text } from '@/shared/ds';
import {
  clockOfSeconds,
  hundredthsOfText,
  MAX_RUN_HUNDREDTHS,
  MAX_RUN_SECONDS,
  milesText,
  secondsOfText,
} from './fitnessWords';
import classes from './RunCard.module.css';
import { useChangeSessionSet } from './useFitnessSessions';

const SECONDS_STEP = 15;
const MILES_STEP = 10;
const HOLD_DELAY_MS = 400;
const HOLD_EVERY_MS = 100;
const HUNDREDTHS = 100;

interface Run {
  seconds: number;
  hundredthMiles: number;
  done: boolean;
}

/**
The line under the run's name: distance, time and, when both are set, pace.
*/
function runLine(run: Run): string {
  const line = `${milesText(run.hundredthMiles)} mi in ${clockOfSeconds(run.seconds)}`;
  if (run.hundredthMiles < 1 || run.seconds < 1) return line;
  const pace = Math.round((run.seconds * HUNDREDTHS) / run.hundredthMiles);
  return `${line} · ${clockOfSeconds(pace)} /mi`;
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
  const latest = useRef(run);
  if (!set) return null;
  const show = (next: Run) => {
    latest.current = next;
    setRun(next);
  };
  const save = () => {
    change.mutate({ id: session.id, n: set.n, set: { ...latest.current, tenths: 0 } });
  };
  const bump = (field: 'seconds' | 'hundredthMiles', by: number, max: number) => {
    const now = latest.current;
    show({ ...now, [field]: Math.min(max, Math.max(1, now[field] + by)) });
  };
  return (
    <Panel kind="surface" p="md" component="section" aria-label={session.title}>
      <Stack gap="sm">
        <ListRow
          name={session.title}
          secondLine={runLine(run)}
          value={
            <IconButton
              kind={run.done ? 'primary' : 'quiet'}
              label={run.done ? 'Done' : 'Mark done'}
              icon={IconCheck}
              isTouchSized
              onClick={() => {
                show({ ...latest.current, done: !latest.current.done });
                save();
              }}
            />
          }
        />
        <Stepper
          label="Time"
          step="15 s"
          value={clockOfSeconds(run.seconds)}
          canDown={run.seconds > 1}
          canUp={run.seconds < MAX_RUN_SECONDS}
          parse={secondsOfText}
          onStep={(by) => {
            bump('seconds', by * SECONDS_STEP, MAX_RUN_SECONDS);
          }}
          onType={(seconds) => {
            show({ ...latest.current, seconds });
          }}
          onCommit={save}
        />
        <Stepper
          label="Miles"
          step="0.1 mi"
          value={milesText(run.hundredthMiles)}
          canDown={run.hundredthMiles > 1}
          canUp={run.hundredthMiles < MAX_RUN_HUNDREDTHS}
          parse={hundredthsOfText}
          onStep={(by) => {
            bump('hundredthMiles', by * MILES_STEP, MAX_RUN_HUNDREDTHS);
          }}
          onType={(hundredthMiles) => {
            show({ ...latest.current, hundredthMiles });
          }}
          onCommit={save}
        />
      </Stack>
    </Panel>
  );
}

/**
One number of the run: fewer and more step it, held they repeat, and a tap
on the number opens it to type. The change is saved when the press ends or
the typing is done.
*/
function Stepper({
  label,
  step,
  value,
  canDown,
  canUp,
  parse,
  onStep,
  onType,
  onCommit,
}: {
  label: string;
  step: string;
  value: string;
  canDown: boolean;
  canUp: boolean;
  parse: (text: string) => number | undefined;
  onStep: (by: number) => void;
  onType: (value: number) => void;
  onCommit: () => void;
}) {
  const [typing, setTyping] = useState<string | undefined>(undefined);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const pressed = useRef(false);
  const stop = () => {
    clearTimeout(timer.current);
    timer.current = undefined;
  };
  useEffect(() => stop, []);
  const press = (by: number) => {
    pressed.current = true;
    onStep(by);
    const repeat = () => {
      onStep(by);
      timer.current = setTimeout(repeat, HOLD_EVERY_MS);
    };
    timer.current = setTimeout(repeat, HOLD_DELAY_MS);
  };
  const release = () => {
    if (timer.current === undefined) return;
    stop();
    onCommit();
  };
  const button = (by: number, what: string, icon: typeof IconPlus, isAllowed: boolean) => (
    <IconButton
      kind="quiet"
      label={`${what} ${step}`}
      icon={icon}
      isTouchSized
      disabled={!isAllowed}
      onPointerDown={() => {
        press(by);
      }}
      onPointerUp={release}
      onPointerLeave={release}
      onPointerCancel={release}
      onClick={() => {
        // A press already stepped on pointer down; a key or a reader's click did not.
        if (pressed.current) {
          pressed.current = false;
          return;
        }
        onStep(by);
        onCommit();
      }}
    />
  );
  const finish = () => {
    const parsed = typing === undefined ? undefined : parse(typing);
    setTyping(undefined);
    if (parsed === undefined) return;
    onType(parsed);
    onCommit();
  };
  return (
    <div className={pick(classes, 'row')}>
      <Stack gap={0}>
        <Text tone="quiet">{label}</Text>
        <Text tone="quiet" size="sm">
          ± {step}
        </Text>
      </Stack>
      {button(-1, 'Less', IconMinus, canDown)}
      {typing === undefined ? (
        <button
          type="button"
          className={pick(classes, 'value')}
          aria-label={`${label} ${value}`}
          onClick={() => {
            setTyping(value);
          }}
        >
          {value}
        </button>
      ) : (
        <TextInput
          aria-label={label}
          value={typing}
          inputMode={label === 'Miles' ? 'decimal' : 'text'}
          w="7ch"
          ref={(node) => {
            node?.focus();
          }}
          onFocus={(event) => {
            event.currentTarget.select();
          }}
          onChange={(event) => {
            setTyping(event.currentTarget.value);
          }}
          onBlur={finish}
          onKeyDown={(event) => {
            if (event.key === 'Enter') finish();
            else if (event.key === 'Escape') setTyping(undefined);
          }}
        />
      )}
      {button(1, 'More', IconPlus, canUp)}
    </div>
  );
}
