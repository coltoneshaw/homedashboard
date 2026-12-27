import { useFamily } from '@/shared/board';
import { useFitnessWeek } from './useFitnessWeek';

/**
The ids of the parents the server sent this reader in the week.
*/
export function useSentIds(): ReadonlySet<number> {
  const week = useFitnessWeek();
  return new Set((week.data?.people ?? []).map((person) => person.personId));
}

/**
The week, and one parent as the family names them when the server sent them to
this reader. A parent the reader is not sent has no `who`.
*/
export function useSentParent(personId: number) {
  const week = useFitnessWeek();
  const found = useFamily().people.find((person) => person.id === personId);
  const isSent = week.data?.people.some((person) => person.personId === personId) === true;
  return { week, isSent, who: isSent ? found : undefined };
}
