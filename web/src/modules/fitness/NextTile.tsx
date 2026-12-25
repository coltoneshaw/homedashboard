import { Group, Stack, VisuallyHidden } from '@mantine/core';
import type { ReactNode } from 'react';
import type { FitnessNext, FitnessNextLift, FitnessPerson } from '@/lib/wire';
import { weekdayShortDay } from '@/lib/dates';
import { useNow } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { FitList, Icon, pick, Text, Tile, Title } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { PersonTile } from './FitnessTiles';
import type { PersonSettings } from './FitnessTiles';
import { milesText, workoutDetail } from './fitnessWords';
import { kindIcon, kindWord } from './kinds';
import {
  heardWeight,
  nextSessions,
  setsText,
  stepText,
  weightText,
  whenText,
} from './nextSessions';
import type { Session } from './nextSessions';
import { previewNext } from './previewWeek';
import classes from './NextTile.module.css';
import { useFitnessNext, useFitnessNexts } from './useFitnessNext';

function sessionName(next: FitnessNext): string {
  return next.name === undefined || next.name === '' ? kindWord(next.kind) : next.name;
}

/**
What the last time was: "Last Thu, Dec 17: 3.04 mi · 27:24 · 9:01 /mi".
*/
function lastText(next: FitnessNext): string | undefined {
  if (!next.last) return undefined;
  const detail = workoutDetail(next.last);
  return `Last ${weekdayShortDay(next.last.day)}${detail === '' ? '' : `: ${detail}`}`;
}

function LiftRow({ lift }: { lift: FitnessNextLift }) {
  const step = stepText(lift);
  return (
    <div className={pick(classes, 'liftRow')}>
      <Text>
        <Text span kind="strong">
          {lift.exercise}
        </Text>{' '}
        <Text span size="sm" tone="quiet">
          {setsText(lift)}
        </Text>
      </Text>
      <Text ta="end">
        <VisuallyHidden>{heardWeight('last', lift.lastTenthPounds)}</VisuallyHidden>
        <span aria-hidden>
          {lift.lastTenthPounds === undefined ? 'New' : weightText(lift.lastTenthPounds)}
        </span>
      </Text>
      <Text ta="end">
        <VisuallyHidden>
          {heardWeight('next', lift.tenthPounds)}
          {step === '' ? '' : `, up ${step.slice(1)}`}
        </VisuallyHidden>
        <Text span kind="strong" aria-hidden>
          {weightText(lift.tenthPounds)}
        </Text>
        {step === '' ? null : (
          <Text span size="sm" kind="strong" aria-hidden>
            {` ${step}`}
          </Text>
        )}
      </Text>
    </div>
  );
}

/**
The session first in line, in full: its name and, for a lift, each lift's last
weight and the next one the server worked out; for a run, its distance.
*/
function FirstSession({
  next,
  today,
  isInList = false,
}: {
  next: FitnessNext;
  today: string;
  isInList?: boolean;
}) {
  const last = lastText(next);
  return (
    <Stack gap="xs" flex={1} miw={0} mih={0}>
      <Group gap="xs" wrap="nowrap" align="flex-start">
        <Icon of={kindIcon(next.kind)} size="md" tone="active" />
        <Title order={4}>
          {whenText(next.day, today)}: {sessionName(next)}
        </Title>
      </Group>
      {next.lifts.length > 0 ? (
        <Stack gap={0} flex={1} miw={0} mih={0}>
          <div className={pick(classes, 'liftRow')} aria-hidden>
            <Text kind="label">Lift</Text>
            <Text kind="label" ta="end">
              Last lb
            </Text>
            <Text kind="label" ta="end">
              Next lb
            </Text>
          </div>
          {isInList ? (
            <Stack gap={0} role="list" aria-label="Lifts">
              {next.lifts.map((lift) => (
                <div key={lift.exercise} role="listitem">
                  <LiftRow lift={lift} />
                </div>
              ))}
            </Stack>
          ) : (
            <FitList label="Lifts" items={next.lifts} keyOf={(lift) => lift.exercise} noun="lifts">
              {(lift) => <LiftRow lift={lift} />}
            </FitList>
          )}
        </Stack>
      ) : null}
      {next.plannedHundredthMiles === undefined ? null : (
        <Text>{milesText(next.plannedHundredthMiles)} mi planned</Text>
      )}
      {last !== undefined && next.lifts.length === 0 ? (
        <Text size="sm" tone="quiet">
          {last}
        </Text>
      ) : null}
    </Stack>
  );
}

/**
A session further on, in a line: its day, its name and the last time.
*/
function LaterSession({ next, today }: { next: FitnessNext; today: string }) {
  const last = lastText(next);
  return (
    <Stack gap={0} miw={0}>
      <Group gap="xs" wrap="nowrap" align="flex-start">
        <Icon of={kindIcon(next.kind)} size="sm" tone="quiet" />
        <Text kind="strong">
          {whenText(next.day, today)}: {sessionName(next)}
        </Text>
      </Group>
      {last === undefined ? null : (
        <Text size="sm" tone="quiet">
          {last}
        </Text>
      )}
    </Stack>
  );
}

function Fetched({
  personId,
  session,
  children,
}: {
  personId: number;
  session: Session;
  children: (next: FitnessNext) => ReactNode;
}) {
  const next = useFitnessNext(personId, session);
  return <QueryState query={next}>{children}</QueryState>;
}

// How many sessions the tall tile looks for: the rest of this week and next.
const COMING = 14;

/**
The tall tile: the coming sessions packed from the top, the first in full and
each later one as a row, ending in "+N more" when they do not all fit.
*/
function ComingSessions({
  person,
  first,
  rest,
}: {
  person: FitnessPerson;
  first: Session;
  rest: readonly Session[];
}) {
  const { today } = useNow();
  // The later rows join as their answers come; one that fails is left out.
  const answers = useFitnessNexts(person.personId, rest);
  const later = rest
    .map((session, index) => ({ key: `${session.day}:${session.kind}`, next: answers[index] }))
    .filter((row): row is { key: string; next: FitnessNext } => row.next !== undefined);
  return (
    <Fetched personId={person.personId} session={first}>
      {(next) => (
        <FitList
          label="Coming up"
          items={[{ key: 'first', next }, ...later]}
          keyOf={(row) => row.key}
          noun="sessions"
          signature={String(later.length)}
        >
          {(row) =>
            row.key === 'first' ? (
              <FirstSession next={row.next} today={today} isInList />
            ) : (
              <LaterSession next={row.next} today={today} />
            )
          }
        </FitList>
      )}
    </Fetched>
  );
}

function NextBody({ person, size }: { person: FitnessPerson; size: TileSize }) {
  const { today } = useNow();
  const [first, ...rest] = nextSessions(person, size === '2x2' ? COMING : 1);
  if (!first) return null;
  if (size === '2x2') return <ComingSessions person={person} first={first} rest={rest} />;
  return (
    <Fetched personId={person.personId} session={first}>
      {(next) => <FirstSession next={next} today={today} />}
    </Fetched>
  );
}

/**
A parent's next session, filled from the plan and the last time: each lift's
weight to lift next, as the server worked it out.
*/
export function NextTile({ settings, size }: WidgetProperties<PersonSettings>) {
  return (
    <PersonTile
      personId={settings.personId}
      label="Next"
      isEmpty={(person) => nextSessions(person, 1).length === 0}
      emptyTitle="Nothing planned"
    >
      {(person) => <NextBody person={person} size={size} />}
    </PersonTile>
  );
}

export function NextPreview() {
  return (
    <Tile label="Next">
      <FirstSession next={previewNext} today={previewNext.day} />
    </Tile>
  );
}
