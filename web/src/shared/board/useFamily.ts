import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';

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
  Where the answer is: `loading` and `failed` have no people at all, so a
  screen draws nobody rather than people the house does not have.
  */
  status: 'loading' | 'failed' | 'ready';
  /**
  Always false: the family is only ever the server's. Kept until the dock
  stops reading it.
  */
  isSample: boolean;
  /**
  Asks the server for the family again, after it failed.
  */
  retry: () => void;
}

// How often a failed read is tried again by itself: a wall nobody touches still comes back.
const RETRY_FAILED = 30_000;

/**
The family. It is the one thing every module shares: the people the server
keeps, in the order a parent gave them. Until the server answers, or when it
fails, there is nobody: never people made up to fill the gap.
*/
export function useFamily(): Family {
  const query = useQuery({
    queryKey: qk.people.list(),
    queryFn: () => api('GET /people'),
    retry: false,
    // Shorter than the default: each face's number moves at midnight, and no event names people then.
    staleTime: 30_000,
    refetchInterval: (asked) => (asked.state.status === 'error' ? RETRY_FAILED : false),
  });
  const { refetch } = query;
  const retry = () => {
    void refetch();
  };
  if (!query.data) {
    return { people: [], status: query.isError ? 'failed' : 'loading', isSample: false, retry };
  }
  return {
    status: 'ready',
    isSample: false,
    retry,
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
nothing until they have loaded.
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
