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
import { useFitnessComing, useFitnessNext } from './useFitnessNext';
import { useShownUnit } from './shownUnit';
import type { WeightUnit } from './fitnessSettings';

function sessionName(next: FitnessNext): string {
  return next.name === undefined || next.name === '' ? kindWord(next.kind) : next.name;
}

/**
What the last time was: "Last Thu, Dec 17: 3.04 mi · 27:24 · 9:01 /mi".
*/
function lastText(next: FitnessNext, unit: WeightUnit): string | undefined {
  if (!next.last) return undefined;
  const detail = workoutDetail(next.last, unit);
  return `Last ${weekdayShortDay(next.last.day)}${detail === '' ? '' : `: ${detail}`}`;
}

function LiftRow({ lift }: { lift: FitnessNextLift }) {
  const unit = useShownUnit();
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
        <VisuallyHidden>{heardWeight('last', lift.lastTenths, unit)}</VisuallyHidden>
        <span aria-hidden>
          {lift.lastTenths === undefined ? 'New' : weightText(lift.lastTenths)}
        </span>
      </Text>
      <Text ta="end">
        <VisuallyHidden>
          {heardWeight('next', lift.tenths, unit)}
          {step === '' ? '' : `, up ${step.slice(1)}`}
        </VisuallyHidden>
        <Text span kind="strong" aria-hidden>
          {weightText(lift.tenths)}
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
  const unit = useShownUnit();
  const last = lastText(next, unit);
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
              {`Last ${unit}`}
            </Text>
            <Text kind="label" ta="end">
              {`Next ${unit}`}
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
  const unit = useShownUnit();
  const last = lastText(next, unit);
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

/**
The tall tile: the coming sessions packed from the top, the first in full and
each later one as a row, ending in "+N more" when they do not all fit.
*/
function ComingSessions({ personId }: { personId: number }) {
  const { today } = useNow();
  const coming = useFitnessComing(personId);
  return (
    <QueryState query={coming}>
      {({ sessions }) => (
        <FitList
          label="Coming up"
          items={sessions}
          keyOf={(next) => `${next.day}:${next.kind}`}
          noun="sessions"
          isScrolled
        >
          {(next) =>
            next === sessions[0] ? (
              <FirstSession next={next} today={today} isInList />
            ) : (
              <LaterSession next={next} today={today} />
            )
          }
        </FitList>
      )}
    </QueryState>
  );
}

function NextBody({ person, size }: { person: FitnessPerson; size: TileSize }) {
  const { today } = useNow();
  const [first] = nextSessions(person, 1);
  if (!first) return null;
  if (size === '2x2') return <ComingSessions personId={person.personId} />;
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
