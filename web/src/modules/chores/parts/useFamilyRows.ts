import { useFamily } from '@/shared/board';

/**
The family as rows for an Admin table or a picker: the id as a string, the name and the color.
*/
export function useFamilyRows() {
  const family = useFamily();
  return family.people.map((person) => ({
    id: String(person.id),
    name: person.name,
    color: person.color,
  }));
}
