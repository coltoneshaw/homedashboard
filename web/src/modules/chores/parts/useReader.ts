import { useSession } from '@/shared/board';

/**
Who is at this screen, as the server says: a parent (however they signed in), a person, or nobody on a bare wall.
*/
export function useReader() {
  const { data } = useSession();
  return {
    isParent: data?.canAdmin === true,
    personId: data?.personId,
  };
}
