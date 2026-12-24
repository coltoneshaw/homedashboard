import { useIsFetching } from '@tanstack/react-query';

/**
True while any read is on its first load: it has no answer yet. A read that
already has one and asks again in the background (a wall that polls) does not
count, so this is not true forever. The screen's main region says it with
`aria-busy`, to a screen reader and to the browser tests alike.
*/
export function useIsFirstLoad(): boolean {
  return useIsFetching({ predicate: (query) => query.state.status === 'pending' }) > 0;
}
