import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { samplePeople } from '@/shared/ds';

/**
One person of the family, as every module may show them: who they are, the
color that is theirs everywhere, and how much of today they have left.
*/
export interface FamilyPerson {
  id: number;
  name: string;
  color: string;
  isKid: boolean;
  /**
  Whether they have a PIN. A face with one asks for it; a kid's face with
  none signs them in with a tap, on the wall only.
  */
  hasPin: boolean;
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

// The sample parents have PINs and the sample kids have none, as the seed's do.
const sample: Family = {
  people: samplePeople.map((person) => ({ ...person, hasPin: !person.isKid })),
  isSample: true,
};

/**
The family. It is the one thing every module shares: the people the server
keeps, in the order a parent gave them. With no server it is the sample
family the drafted screens were drawn with.
*/
export function useFamily(): Family {
  const query = useQuery({
    queryKey: qk.people.list(),
    queryFn: () => api('GET /people'),
    retry: false,
    // Shorter than the default: each face's number moves at midnight, and no event names people then.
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
      hasPin: person.hasPin,
      left: person.leftCount,
    })),
  };
}

/**
The ids of the people the server keeps, in the order a parent gave them, or
nothing until they have loaded. Unlike `useFamily` it never falls back to the
sample family, so a real household never flashes people it does not have.
*/
export function usePeopleIds(): readonly number[] | undefined {
  const query = useQuery({
    queryKey: qk.people.list(),
    queryFn: () => api('GET /people'),
    retry: false,
    // Shorter than the default: each face's number moves at midnight, and no event names people then.
    staleTime: 30_000,
  });
  return query.data?.people.map((person) => person.id);
}
