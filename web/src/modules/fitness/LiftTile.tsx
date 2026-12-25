import { Group, Stack } from '@mantine/core';
import type { FitnessStrength } from '@/lib/wire';
import { shortDay } from '@/lib/dates';
import { useFamily, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Barbell, DotLine, Figure, Text, Tile } from '@/shared/ds';
import { Kept } from './FitnessTiles';
import { platesOf, tenthsText, weightOf } from './fitnessWords';
import { previewLifts } from './previewWeek';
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
The plate drawn full height for each unit.
*/
const TALLEST: Record<FitnessStrength['unit'], number> = { lb: 45, kg: 20 };

/**
Under the load, what it is lifted with: the bar with its plates the server
loaded, or the bar alone; for a dumbbell lift, the weight in each hand; and
for a barbell lift under the bar, that it is lighter than the bar. Nothing
when the plates cannot make the weight.
*/
function LoadedBar({ lift }: { lift: FitnessStrength }) {
  if (lift.equipment === 'dumbbell') {
    return (
      <Text size="sm" kind="strong">
        {`Each dumbbell ${tenthsText(lift.nextTenths)} ${lift.unit}`}
      </Text>
    );
  }
  if (lift.equipment !== 'barbell' || lift.barTenth === undefined) return null;
  if (lift.nextTenths < lift.barTenth) {
    return (
      <Text size="sm" kind="strong">
        Lighter than the bar
      </Text>
    );
  }
  const isBarAlone = lift.nextTenths === lift.barTenth;
  if (!isBarAlone && lift.platesPerSideHundredths.length === 0) return null;
  return (
    <Barbell
      plates={platesOf(lift.platesPerSideHundredths)}
      bar={weightOf(lift.barTenth)}
      unit={lift.unit}
      tallest={TALLEST[lift.unit]}
    />
  );
}

function LiftBody({ lift }: { lift: FitnessStrength }) {
  const isUp = lift.nextTenths > lift.lastTenths;
  return (
    <Group gap="lg" wrap="nowrap" align="stretch" miw={0} mih={0} style={{ flex: 1 }}>
      <Stack gap={0} justify="center" miw={0}>
        <Text kind="label">Load today</Text>
        <Text kind="strong" size="xl">
          <Figure value={`${tenthsText(lift.nextTenths)} ${lift.unit}`} />
          {isUp ? (
            <Text span size="sm" kind="strong">
              {' '}
              <Figure value={`+${tenthsText(lift.stepTenths)}`} />
            </Text>
          ) : null}
        </Text>
        <LoadedBar lift={lift} />
      </Stack>
      <DotLine
        values={lift.recent.map((session) => ({ on: session.day, value: session.topTenths }))}
        next={lift.nextTenths}
        format={(tenths) => `${tenthsText(tenths)} ${lift.unit}`}
        label={lift.lift}
      />
    </Group>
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
      {...(found && isSent && { hint: shortDay(found.lastDay) })}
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

export function LiftPreview() {
  const lift = previewLifts[0];
  return lift ? (
    <Tile label={lift.lift} hint={shortDay(lift.lastDay)}>
      <LiftBody lift={lift} />
    </Tile>
  ) : null;
}
