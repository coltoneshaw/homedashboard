import { Stack, TextInput } from '@mantine/core';
import { IconMinus, IconPlus } from '@tabler/icons-react';
import { useEffect, useRef, useState } from 'react';
import type { FitnessSession } from '@/lib/wire';
import { FailCallout, IconButton, ListRow, Panel, pick, Text } from '@/shared/ds';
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
person checks or changes them, and Finish saves it. While no press or typing
is going on, the card shows what the server holds, so a refused save goes
back and a change from another screen comes in.
*/
export function RunCard({ session }: { session: FitnessSession }) {
  const set = session.lifts[0]?.sets[0];
  const change = useChangeSessionSet();
  const held: Run = {
    seconds: set?.seconds ?? 0,
    hundredthMiles: set?.hundredthMiles ?? 0,
    done: set?.done ?? false,
  };
  const key = `${String(held.seconds)}/${String(held.hundredthMiles)}/${String(held.done)}`;
  const [run, setRun] = useState<Run>(held);
  const [seen, setSeen] = useState(key);
  const [isBusy, setBusy] = useState(false);
  if (!isBusy && seen !== key) {
    setSeen(key);
    setRun(held);
  }
  const latest = useRef(run);
  useEffect(() => {
    latest.current = run;
  });
  if (!set) return null;
  const show = (next: Run) => {
    latest.current = next;
    setRun(next);
  };
  const save = () => {
    setSeen(key);
    change.mutate(
      { id: session.id, n: set.n, set: { ...latest.current, tenths: 0 } },
      {
        onError: () => {
          show(held);
        },
      },
    );
  };
  const canBump = (field: 'seconds' | 'hundredthMiles', by: number, max: number) => {
    const now = latest.current;
    const next = Math.min(max, Math.max(1, now[field] + by));
    show({ ...now, [field]: next });
    return by > 0 ? next < max : next > 1;
  };
  return (
    <Panel kind="surface" p="md" component="section" aria-label={session.title}>
      <Stack gap="sm">
        <ListRow name={session.title} secondLine={runLine(run)} />
        <FailCallout error={change.error} />
        <Stepper
          label="Time"
          step="15 s"
          value={clockOfSeconds(run.seconds)}
          canDown={run.seconds > 1}
          canUp={run.seconds < MAX_RUN_SECONDS}
          parse={secondsOfText}
          onStep={(by) => canBump('seconds', by * SECONDS_STEP, MAX_RUN_SECONDS)}
          onType={(seconds) => {
            show({ ...latest.current, seconds });
          }}
          onCommit={save}
          onBusy={setBusy}
        />
        <Stepper
          label="Miles"
          step="0.1 mi"
          value={milesText(run.hundredthMiles)}
          canDown={run.hundredthMiles > 1}
          canUp={run.hundredthMiles < MAX_RUN_HUNDREDTHS}
          parse={hundredthsOfText}
          onStep={(by) => canBump('hundredthMiles', by * MILES_STEP, MAX_RUN_HUNDREDTHS)}
          onType={(hundredthMiles) => {
            show({ ...latest.current, hundredthMiles });
          }}
          onCommit={save}
          onBusy={setBusy}
        />
      </Stack>
    </Panel>
  );
}

/**
One number of the run: fewer and more step it, held they repeat, and a tap
on the number opens it to type. The change is saved when the press ends,
the held press reaches the limit, or the typing is done. `onStep` answers
whether the number can still move that way; `onBusy` says while a press or
typing is going on.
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
  onBusy,
}: {
  label: string;
  step: string;
  value: string;
  canDown: boolean;
  canUp: boolean;
  parse: (text: string) => number | undefined;
  onStep: (by: number) => boolean;
  onType: (value: number) => void;
  onCommit: () => void;
  onBusy: (isBusy: boolean) => void;
}) {
  const [typing, setTyping] = useState<string | undefined>(undefined);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  const stop = () => {
    clearTimeout(timer.current);
    timer.current = undefined;
  };
  useEffect(() => stop, []);
  const done = () => {
    stop();
    onCommit();
    onBusy(false);
  };
  const press = (by: number) => {
    onBusy(true);
    // At the limit the button goes disabled and hears no release, so the press ends here.
    if (!onStep(by)) {
      done();
      return;
    }
    const repeat = () => {
      if (!onStep(by)) {
        done();
        return;
      }
      timer.current = setTimeout(repeat, HOLD_EVERY_MS);
    };
    timer.current = setTimeout(repeat, HOLD_DELAY_MS);
  };
  const release = () => {
    if (timer.current === undefined) return;
    done();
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
      onClick={(event) => {
        // A pointer's click already stepped on pointer down; a key's click has no detail.
        if (event.detail > 0) return;
        onStep(by);
        onCommit();
      }}
    />
  );
  const finish = () => {
    const parsed = typing === undefined ? undefined : parse(typing);
    setTyping(undefined);
    if (parsed !== undefined) {
      onType(parsed);
      onCommit();
    }
    onBusy(false);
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
            onBusy(true);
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
            else if (event.key === 'Escape') {
              setTyping(undefined);
              onBusy(false);
            }
          }}
        />
      )}
      {button(1, 'More', IconPlus, canUp)}
    </div>
  );
}
