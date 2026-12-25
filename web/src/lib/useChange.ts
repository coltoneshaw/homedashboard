import { useMutation, useQueryClient } from '@tanstack/react-query';
import { useRef } from 'react';
import type { QueryKey } from '@tanstack/react-query';
import { call, PadClosed } from './api';
import type { Route, RouteInput, TakesNothing } from './api';
import { readerTurn } from './readerTurn';
import { routeTopics } from './routes';
import type { Routes } from './routes';

interface Meanwhile<Held, Given> {
  /**
  The query that shows what is being changed.
  */
  key: QueryKey;
  /**
  What it should say as if the change had already happened.
  */
  apply: (held: Held, given: Given) => Held;
}

interface ChangeOptions<R extends Route, Given, Held> {
  /**
  Shows the change at once, before the server has answered: a tick that
  feels instant. If the server refuses, what was there is put back.
  */
  meanwhile?: Meanwhile<Held, Given>;
  /**
  Does something with the answer: keeps it as the new value of a query.
  */
  after?: (answer: Routes[R]['response'], given: Given) => void;
  /**
  How long the finished write stays in the mutation cache with what it was
  sent. 0 for a write that carries a secret: nothing is left behind.
  */
  gcTime?: number;
  /**
  False for a write nobody asked for: a refusal that would bring up a PIN pad
  is thrown instead, and nothing is asked. Left out, it asks.
  */
  willAsk?: boolean;
  /**
  'always' for a write that must be tried now and fail now: with the network
  down it fails at once instead of waiting to be sent when it comes back.
  Left out, TanStack's default holds the write until the network returns.
  */
  networkMode?: 'always';
}

type Ask<R extends Route, Given> = (given: Given) => RouteInput<R>;

type ChangeArguments<R extends Route, Given, Held> =
  TakesNothing<R> extends true
    ? [ask?: Ask<R, Given>, options?: ChangeOptions<R, Given, Held>]
    : [ask: Ask<R, Given>, options?: ChangeOptions<R, Given, Held>];

/**
A change to the server: one write, named by its route like `api()`.

    const water = useChange('PUT /plants/{name}/watered', (name: string) => ({ path: { name } }));
    water.mutate('Fern');

What it makes stale is not written here. The route's operation says which
topics it tells (`kit.Tells` on the server), and every query under them is
read again once the change has settled, whether it worked or not. So a
module never pairs a write with the keys to invalidate by hand.

`meanwhile` shows the change before the answer comes back and undoes it on a
refusal. The result is TanStack's mutation: `mutate`, `isPending`, `error`.
Call it inside a named hook in a `.ts` file, like `useQuery`.
*/
export function useChange<R extends Route, Given = void, Held = unknown>(
  route: R,
  ...[ask, options]: ChangeArguments<R, Given, Held>
) {
  const client = useQueryClient();
  const meanwhile = options?.meanwhile;
  const mutation = useMutation({
    ...(options?.gcTime !== undefined && { gcTime: options.gcTime }),
    ...(options?.networkMode !== undefined && { networkMode: options.networkMode }),
    mutationFn: (given: Given) =>
      call(route, ask?.(given), options?.willAsk === undefined ? {} : { willAsk: options.willAsk }),
    onMutate: async (given: Given) => {
      // Who it was made for: an answer that comes back after the reader
      // changed writes nothing (`lib/readerTurn`).
      const turn = readerTurn(client);
      if (!meanwhile) return { turn };
      await client.cancelQueries({ queryKey: meanwhile.key });
      const before = client.getQueryData<Held>(meanwhile.key);
      if (before !== undefined) {
        client.setQueryData<Held>(meanwhile.key, meanwhile.apply(before, given));
      }
      return { turn, before };
    },
    onError: (_error, _given, kept) => {
      if (kept?.turn !== readerTurn(client)) return;
      if (meanwhile && kept.before !== undefined) {
        client.setQueryData<Held>(meanwhile.key, kept.before);
      }
    },
    onSuccess: (answer, given, kept) => {
      if (kept.turn !== readerTurn(client)) return;
      options?.after?.(answer, given);
    },
    onSettled: () =>
      Promise.all(
        (routeTopics[route] ?? []).map((topic) => client.invalidateQueries({ queryKey: [topic] })),
      ),
  });
  // A PIN pad closed without a PIN is the person's own choice, not a failure: the mutation goes back
  // to idle, so `error` and `isError` never show it and a per-call `onError` or `onSettled` never
  // hears it. `mutateAsync` still rejects with it, so a dialog knows nothing was saved and stays open.
  const { mutate, mutateAsync, reset } = mutation;
  // Which write of this hook was made last. The hook's state (`error`, `isPending`) is that write's,
  // so a closed pad clears it only while its write is still the latest: a newer write that is
  // running, failed or done keeps its own state.
  const latest = useRef(0);
  const resetIfLatest = (write: number) => {
    if (latest.current === write) reset();
  };
  // TanStack takes the variables as an optional first argument when there are none, so the two
  // functions are wrapped by their own argument lists, and handed back the same shape.
  const quietly = (write: number, callbacks: Parameters<typeof mutate>[1] | undefined) => ({
    ...callbacks,
    onError: (error: Error, ...heard: unknown[]) => {
      if (error instanceof PadClosed) {
        resetIfLatest(write);
        return;
      }
      (callbacks?.onError as ((...all: unknown[]) => void) | undefined)?.(error, ...heard);
    },
    onSettled: (data: unknown, error: Error | null, ...heard: unknown[]) => {
      if (error instanceof PadClosed) return;
      (callbacks?.onSettled as ((...all: unknown[]) => void) | undefined)?.(data, error, ...heard);
    },
  });
  return {
    ...mutation,
    mutate: (...[given, callbacks]: Parameters<typeof mutate>) => {
      latest.current += 1;
      mutate(
        ...([given, quietly(latest.current, callbacks)] as unknown as Parameters<typeof mutate>),
      );
    },
    mutateAsync: async (...[given, callbacks]: Parameters<typeof mutateAsync>) => {
      latest.current += 1;
      const write = latest.current;
      try {
        return await mutateAsync(
          ...([given, callbacks] as unknown as Parameters<typeof mutateAsync>),
        );
      } catch (error: unknown) {
        if (error instanceof PadClosed) resetIfLatest(write);
        throw error;
      }
    },
  };
}
