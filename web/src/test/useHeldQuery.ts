import { useQuery } from '@tanstack/react-query';

/**
A read that never answers, for a test of a tile that waits. `isHeld` is a read
its hook holds back (`enabled: false`): pending, and not being fetched.
*/
export function useHeldQuery(isHeld: boolean) {
  return useQuery({
    queryKey: ['held-test', isHeld],
    queryFn: () => new Promise<{ dishes: string[] }>(() => undefined),
    enabled: !isHeld,
  });
}
