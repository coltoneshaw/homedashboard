import { notifyManager, useIsFetching } from '@tanstack/react-query';
import { useEffect, useState } from 'react';

/**
True while any read is on its first load: it has no answer yet. A read that
already has one and asks again in the background (a wall that polls) does not
count, so this is not true forever. The screen's main region says it with
`aria-busy`, to a screen reader and to the browser tests alike.

A screen's first render is busy too: its reads start when they subscribe, after
the screen is drawn, and are heard one notify tick later. The mark clears only
after that tick, so a page is never seen as settled before it has begun to load.
*/
export function useIsFirstLoad(): boolean {
  const [isStarting, setIsStarting] = useState(true);
  useEffect(() => {
    notifyManager.schedule(() => {
      setIsStarting(false);
    });
  }, []);
  const loading = useIsFetching({ predicate: (query) => query.state.status === 'pending' });
  return isStarting || loading > 0;
}
