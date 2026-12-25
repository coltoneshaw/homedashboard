import { Group, Stack } from '@mantine/core';
import type { FitnessStrength } from '@/lib/wire';
import { shortDay } from '@/lib/dates';
import { useFamily, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { BigNumber, Text, Tile, ValueBars } from '@/shared/ds';
import { Kept } from './FitnessTiles';
import { poundsText } from './fitnessWords';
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

const COUNT_WORDS = ['', 'one', 'two', 'three', 'four', 'five'];

function LiftBody({ lift }: { lift: FitnessStrength }) {
  const isUp = lift.nextTenthPounds > lift.lastTenthPounds;
  const count = lift.recent.length;
  return (
    <Group gap="lg" wrap="nowrap" align="flex-end" miw={0} mih={0}>
      <Stack gap="xs" miw={0}>
        <Group gap="md" wrap="nowrap" align="flex-end">
          <Stack gap={0}>
            <Text kind="label">Last</Text>
            <BigNumber big={poundsText(lift.lastTenthPounds)} small="lb" />
          </Stack>
          <Stack gap={0}>
            <Text kind="label">Next</Text>
            <Text kind="strong">
              {poundsText(lift.nextTenthPounds)}
              {isUp ? (
                <Text span size="sm" kind="strong">
                  {` +${poundsText(lift.stepTenthPounds)}`}
                </Text>
              ) : null}
            </Text>
          </Stack>
        </Group>
        <Text size="sm" tone="quiet">
          Best {poundsText(lift.bestTenthPounds)} lb
        </Text>
      </Stack>
      <ValueBars
        values={lift.recent.map((session) => session.topTenthPounds / 10)}
        label={`${lift.lift}, last ${COUNT_WORDS[count] ?? String(count)}`}
        unit="pounds"
      />
    </Group>
  );
}

/**
One lift of a parent: its last weight, the next one the server worked out,
its best, and its last sessions as bars.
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
