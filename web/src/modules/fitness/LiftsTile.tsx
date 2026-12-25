import { Group, Stack } from '@mantine/core';
import type { FitnessStrength } from '@/lib/wire';
import { shortDay } from '@/lib/dates';
import { useFamily, WidgetTile } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { FitList, Text, Tile } from '@/shared/ds';
import { Kept } from './FitnessTiles';
import type { PersonSettings } from './FitnessTiles';
import { tenthsText } from './fitnessWords';
import { previewLifts } from './previewWeek';
import { useFitnessWeek } from './useFitnessWeek';
import { useStrength } from './useStrength';

function LiftRow({ lift }: { lift: FitnessStrength }) {
  return (
    <Group justify="space-between" wrap="nowrap" gap="sm" miw={0} py="xs">
      <Stack gap={0} miw={0}>
        <Text kind="strong">{lift.lift}</Text>
        <Text size="sm" tone="quiet">
          {shortDay(lift.lastDay)}
        </Text>
      </Stack>
      <Stack gap={0} align="flex-end">
        <Text kind="strong">{`${tenthsText(lift.lastTenths)} ${lift.unit}`}</Text>
        <Text size="sm" tone="quiet">
          Best {tenthsText(lift.bestTenths)}
        </Text>
      </Stack>
    </Group>
  );
}

function LiftsBody({ lifts }: { lifts: readonly FitnessStrength[] }) {
  return (
    <Stack gap="sm" flex={1} miw={0} mih={0}>
      <FitList label="Lifts" items={lifts} keyOf={(lift) => lift.lift} noun="lifts">
        {(lift) => <LiftRow lift={lift} />}
      </FitList>
    </Stack>
  );
}

/**
A parent's lifts, latest first: each one's last weight, its best and the day.
*/
export function LiftsTile({ settings }: WidgetProperties<PersonSettings>) {
  const week = useFitnessWeek();
  const strength = useStrength();
  const family = useFamily();
  // Whose tile it is comes from the week the server sent; until it is read the tile waits.
  if (!week.data) {
    return (
      <WidgetTile label="Lifts" query={week}>
        {() => null}
      </WidgetTile>
    );
  }
  const who = family.people.find((person) => person.id === settings.personId);
  const isSent = week.data.people.some((person) => person.personId === settings.personId);
  const isKept = week.data.isKept;
  const frame =
    isSent && who !== undefined
      ? { hint: who.name, owner: { color: who.color }, title: `${who.name}: Lifts` }
      : {};
  const theirs = (lifts: readonly FitnessStrength[]) =>
    lifts
      .filter((lift) => lift.personId === settings.personId)
      .toSorted((a, b) => b.lastDay.localeCompare(a.lastDay) || a.lift.localeCompare(b.lift));
  return (
    <WidgetTile
      label="Lifts"
      {...frame}
      query={strength}
      isEmpty={(data) => isSent && theirs(data.lifts).length === 0}
      emptyTitle="No lifts yet"
    >
      {(data) => (isSent ? <LiftsBody lifts={theirs(data.lifts)} /> : <Kept isKept={isKept} />)}
    </WidgetTile>
  );
}

export function LiftsPreview() {
  return (
    <Tile label="Lifts">
      <LiftsBody lifts={previewLifts} />
    </Tile>
  );
}
