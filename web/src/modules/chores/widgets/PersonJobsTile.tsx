import type { WidgetProperties } from '@/shared/board';
import { ChoreCard } from '@/shared/ds';
import { useChores } from '../choresStore';

/**
One person's jobs on a board, in their colour: this week's, then this month's.
*/
export function PersonJobsTile({ settings }: WidgetProperties<{ personId: number }>) {
  const { people, toggle } = useChores();
  const person = people.find((candidate) => candidate.id === settings.personId);
  if (!person) return null;
  return (
    <ChoreCard
      name={person.name}
      color={person.color}
      weekly={person.weekly}
      monthly={person.monthly}
      onToggle={toggle}
    />
  );
}
