import { useFamily, useFrame } from '@/shared/board';
import { useChores } from '../choresStore';

/**
The jobs of the person a board is for, or nothing on a board that is nobody's.
*/
export function useMine() {
  const { people: family } = useFamily();
  const personId = useFrame()?.personId;
  const { people, toggle } = useChores();
  const mine = people.find((person) => person.id === personId);
  const who = family.find((person) => person.id === personId);
  return mine && who ? { mine, who, toggle } : undefined;
}
