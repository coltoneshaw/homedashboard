import { notifyManager, useIsFetching } from '@tanstack/react-query';
import { useEffect, useState } from 'react';

/**
True while any read is on its first load: it has no answer yet. A read that
already has one and asks again in the background (a wall that polls) does not
count, so this is not true forever. The screen's main region says it with
`aria-busy`, to a screen reader and to the browser tests alike.

A screen is busy for one notify tick more than its reads: on its first render,
and each time the last first load finishes. Its reads start when they subscribe,
after the screen is drawn, and are heard one tick later; a board that answers
mounts its tiles, and their reads start in that tick. Holding the mark across it
means the page is never seen as settled before what it just drew has begun to
load. If nothing new began, the mark clears at that tick and no later.
*/
export function useIsFirstLoad(): boolean {
  // Each hold is numbered, and each release names the hold it ends. A boolean
  // could go false and back to true in one render that React never commits,
  // so the effect would see no change and nothing would end the new hold: the
  // page stayed busy for good.
  const [hold, setHold] = useState(1);
  const [released, setReleased] = useState(0);
  const [wasLoading, setWasLoading] = useState(false);
  const isLoading = useIsFetching({ predicate: (query) => query.state.status === 'pending' }) > 0;
  if (isLoading !== wasLoading) {
    setWasLoading(isLoading);
    if (!isLoading) setHold(hold + 1);
  }
  useEffect(() => {
    notifyManager.schedule(() => {
      setReleased(hold);
    });
  }, [hold]);
  return hold !== released || isLoading;
}
