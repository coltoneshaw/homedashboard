import { useHere } from '@/shared/board';

/**
Whether whoever is signed in here may add to and change this person's
tasks: a parent anyone's, a kid only their own, the bare wall nobody's. It
only decides what is drawn; the server decides what is done.
*/
export function useCanChangeTasks(personId: number): boolean {
  const { person } = useHere();
  return person !== undefined && (!person.isKid || person.id === personId);
}
