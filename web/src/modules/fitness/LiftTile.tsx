import { Box, Group } from '@mantine/core';
import type { ReactNode } from 'react';
import type { FitnessStrength } from '@/lib/wire';
import { shortDay } from '@/lib/dates';
import { useFamily, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Barbell, DotLine, Figure, pick, Text, Tile, Title } from '@/shared/ds';
import { Kept } from './FitnessTiles';
import classes from './LiftTile.module.css';
import { platesOf, tenthsText, weightOf } from './fitnessWords';
import { previewLiftNamed } from './previewWeek';
import { useFitnessWeek } from './useFitnessWeek';
import { useStrength } from './useStrength';

/**
Whose lift and which one a tile shows.
*/
export interface LiftSettings {
  personId: number;
  lift: string;
}

/**
What the load is lifted with: the bar with its plates the server loaded, or
the bar alone; for a dumbbell lift, the weight in each hand; for a barbell
lift under the bar, that it is lighter than the bar. Nothing when the plates
cannot make the weight.
*/
function loadOf(lift: FitnessStrength): { bar?: ReactNode; words?: string } {
  if (lift.equipment === 'dumbbell') {
    return { words: `Each dumbbell ${tenthsText(lift.nextTenths)} ${lift.unit}` };
  }
  if (lift.equipment !== 'barbell' || lift.barTenth === undefined) return {};
  if (lift.nextTenths < lift.barTenth) return { words: 'Lighter than the bar' };
  const isBarAlone = lift.nextTenths === lift.barTenth;
  if (!isBarAlone && lift.platesPerSideHundredths.length === 0) return {};
  return {
    bar: (
      <Barbell
        plates={platesOf(lift.platesPerSideHundredths)}
        bar={weightOf(lift.barTenth)}
        unit={lift.unit}
        isFilling
      />
    ),
  };
}

// When the lift was last done and its weight: a narrow line shows only the next one.
function lastWords(lift: FitnessStrength): string {
  return `${shortDay(lift.lastDay)} · ${tenthsText(lift.lastTenths)} ${lift.unit}`;
}

function Next({ lift }: { lift: FitnessStrength }) {
  const isUp = lift.nextTenths > lift.lastTenths;
  return (
    <Group gap="xs" wrap="nowrap" align="baseline">
      <Title order={1} isHeading={false} lh={1}>
        <Figure value={tenthsText(lift.nextTenths)} />
      </Title>
      <Text kind="strong">{lift.unit}</Text>
      {isUp ? (
        <Text size="sm" kind="strong">
          <Figure value={`+${tenthsText(lift.stepTenths)}`} />
        </Text>
      ) : null}
    </Group>
  );
}

/*
On a wide tile the bar stands the full height on the left and the number and
the line take the rest; on a narrow one the number, then the bar on its own
row, then the line. The line gives way first; the bar never shrinks for it.
*/
function LiftBody({ lift }: { lift: FitnessStrength }) {
  const { bar, words } = loadOf(lift);
  return (
    <Box className={pick(classes, 'body')}>
      <Box className={pick(classes, 'layout')}>
        {bar === undefined ? null : <Box className={pick(classes, 'bar')}>{bar}</Box>}
        <Box className={pick(classes, 'side')}>
          <Box className={pick(classes, 'big')}>
            <Next lift={lift} />
            {words === undefined ? null : (
              <Text size="sm" kind="strong">
                {words}
              </Text>
            )}
          </Box>
          <Box className={pick(classes, 'trend')}>
            <Box className={pick(classes, 'line')}>
              <DotLine
                values={lift.recent.map((session) => ({
                  on: session.day,
                  value: session.topTenths,
                }))}
                next={lift.nextTenths}
                format={(tenths) => `${tenthsText(tenths)} ${lift.unit}`}
                label={lift.lift}
              />
            </Box>
          </Box>
        </Box>
      </Box>
    </Box>
  );
}

/**
One lift of a parent: the load the server worked out for today, the bar with
its plates for a barbell lift, and its last sessions as a line of dots.
*/
export function LiftTile({ settings }: WidgetProperties<LiftSettings>) {
  const week = useFitnessWeek();
  const strength = useStrength();
  const family = useFamily();
  if (!week.data) {
    return (
      <WidgetTile label={settings.lift} query={week}>
        {() => null}
      </WidgetTile>
    );
  }
  const who = family.people.find((person) => person.id === settings.personId);
  const isSent = week.data.people.some((person) => person.personId === settings.personId);
  const isKept = week.data.isKept;
  const find = (lifts: readonly FitnessStrength[]) =>
    lifts.find((lift) => lift.personId === settings.personId && lift.lift === settings.lift);
  const frame =
    isSent && who !== undefined
      ? { owner: { color: who.color }, title: `${who.name}: ${settings.lift}` }
      : {};
  const found = strength.data && find(strength.data.lifts);
  return (
    <WidgetTile
      label={isSent ? settings.lift : 'Lift'}
      {...(found && isSent && { hint: lastWords(found) })}
      {...frame}
      query={strength}
      isEmpty={(data) => isSent && (settings.lift === '' || find(data.lifts) === undefined)}
      emptyTitle={settings.lift === '' ? 'No lift picked' : 'Not lifted yet'}
    >
      {(data) => {
        const lift = find(data.lifts);
        return isSent && lift ? <LiftBody lift={lift} /> : <Kept isKept={isKept} />;
      }}
    </WidgetTile>
  );
}

export function LiftPreview({ settings }: { settings: LiftSettings }) {
  const lift = previewLiftNamed(settings.lift);
  return (
    <Tile label={lift.lift} hint={lastWords(lift)}>
      <LiftBody lift={lift} />
    </Tile>
  );
}
