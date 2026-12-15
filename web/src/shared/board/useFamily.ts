import { useQuery } from '@tanstack/react-query';
import { apiJson } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { PersonList } from '@/lib/wire';
import { samplePeople } from '@/shared/ds';

/**
One person of the family, as every module may show them: who they are, the
colour that is theirs everywhere, and how much of today they have left.
*/
export interface FamilyPerson {
  id: number;
  name: string;
  color: string;
  isKid: boolean;
  left: number;
}

export interface Family {
  people: readonly FamilyPerson[];
  /**
  True when the people are the sample family, because there is no server or
  this screen has not been let in. What the modules say about them is then
  sample too.
  */
  isSample: boolean;
}

const sample: Family = { people: samplePeople, isSample: true };

/**
The family. It is the one thing every module shares: the people the server
keeps, in the order a parent gave them. With no server it is the sample
family the drafted screens were drawn with.
*/
export function useFamily(): Family {
  const query = useQuery({
    queryKey: qk.people.list(),
    queryFn: () => apiJson<PersonList>('GET', '/people'),
    retry: false,
    staleTime: 30_000,
  });
  if (!query.data) return sample;
  return {
    isSample: false,
    people: query.data.people.map((person) => ({
      id: person.id,
      name: person.name,
      color: person.color,
      isKid: person.role === 'kid',
      left: person.leftCount,
    })),
  };
}
