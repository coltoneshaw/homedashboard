import { Group } from '@mantine/core';
import type { FitnessPerson } from '@/lib/wire';
import { Badge, BigNumber, Text } from '@/shared/ds';

/**
On pace or Behind, coral only when behind. Nothing in a rest week.
*/
export function PaceBadge({ person }: { person: FitnessPerson }) {
  if (person.isRestWeek) return null;
  return person.isOnPace ? (
    <Badge tone="plain">On pace</Badge>
  ) : (
    <Badge tone="attention">Behind</Badge>
  );
}

/**
The week's score as one big number: "2 of 5", or "Rest week" when nothing is planned.
*/
export function BigScore({ person }: { person: FitnessPerson }) {
  if (person.isRestWeek) {
    return (
      <BigNumber
        big="Rest week"
        small={person.done > 0 ? `${String(person.done)} done` : ''}
        stacked
      />
    );
  }
  return <BigNumber big={String(person.done)} small={`of ${String(person.planned)}`} />;
}

/**
The score on one line, for the foot of a tile.
*/
export function ScoreLine({ person }: { person: FitnessPerson }) {
  return (
    <Group gap="xs" wrap="nowrap">
      <Text kind="strong">
        {person.isRestWeek ? 'Rest week' : `${String(person.done)} of ${String(person.planned)}`}
      </Text>
      <PaceBadge person={person} />
    </Group>
  );
}
