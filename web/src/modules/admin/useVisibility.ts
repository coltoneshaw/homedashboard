import { useQuery } from '@tanstack/react-query';
import { useRef, useState } from 'react';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { useChange } from '@/lib/useChange';
import type { VisibilityRule } from '@/lib/wire';

/**
Who besides the parents sees a thing: the whole family, the children named, or nobody.
*/
export type Audience = Pick<VisibilityRule, 'audience' | 'personIds'>;

/**
Everything the modules keep that can be shown to some of the family, and
who sees each. The server works out who sees a thing (`effective`, and
`inheritedFrom` when a rule above decides); the screen only draws it.
*/
export function useVisibility() {
  const query = useQuery({
    queryKey: qk.visibility.list(),
    queryFn: () => api('GET /visibility'),
    retry: false,
    staleTime: 30_000,
  });
  return { query, things: query.data?.things ?? [] };
}

/**
Says who sees a thing, or clears its own rule so it follows what it is in.
Every pick is sent, even when it is what the thing already has: the server
decides, and a rule on the thing itself is how a parent pins it. A write in
flight blocks the next, so a double tap sends once.
*/
export function useSetVisibility() {
  const put = useChange(
    'PUT /visibility/{thing}',
    ({ thing, audience, personIds }: Audience & { thing: string }) => ({
      path: { thing },
      body: { audience, personIds: [...personIds] },
    }),
  );
  const forget = useChange('DELETE /visibility/{thing}', (thing: string) => ({
    path: { thing },
  }));
  const [isBusy, setBusy] = useState(false);
  const [error, setError] = useState<Error>();
  const running = useRef(false);

  const didSettle = async (writes: readonly Promise<unknown>[]) => {
    const results = await Promise.allSettled(writes);
    const refused = results.find((result) => result.status === 'rejected');
    if (!refused) return true;
    const reason: unknown = refused.reason;
    setError(reason instanceof Error ? reason : new Error('That did not work.'));
    return false;
  };
  const didRunOnce = async (start: () => readonly Promise<unknown>[]) => {
    if (running.current) return false;
    running.current = true;
    setBusy(true);
    setError(undefined);
    const isDone = await didSettle(start());
    running.current = false;
    setBusy(false);
    return isDone;
  };

  return {
    /**
    Writes the audience on each thing. True when the server took them all.
    */
    give: (things: readonly string[], { audience, personIds }: Audience) =>
      didRunOnce(() => things.map((thing) => put.mutateAsync({ thing, audience, personIds }))),
    /**
    Clears each thing's own rule. True when the server took them all.
    */
    clear: (things: readonly string[]) =>
      didRunOnce(() => things.map((thing) => forget.mutateAsync(thing))),
    /**
    Forgets the last refusal, for when the dialog closes.
    */
    reset: () => {
      setError(undefined);
    },
    isBusy,
    error,
  };
}
