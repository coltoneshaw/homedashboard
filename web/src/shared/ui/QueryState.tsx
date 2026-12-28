import { Box, Stack, VisuallyHidden } from '@mantine/core';
import type { UseQueryResult } from '@tanstack/react-query';
import { useEffect, useState, type ReactNode } from 'react';
import { ApiError } from '@/lib/api';
import { Callout } from '@/shared/ds';

/**
The height Mantine's spinner took, so the space waiting holds is the same.
*/
const SPINNER = 36;

/**
How long a first answer may take before the page says it cannot reach the server.
*/
export const SAY_AFTER = 5000;

/**
How often a page asks again after it could not reach the server: React Query
asks again on reconnect, but weak Wi-Fi may never drop. A request that hangs
fails by itself after `ANSWER_WITHIN` (`lib/api`) and is asked again here.
*/
export const ASK_AGAIN_EVERY = 15_000;

interface QueryStateProperties<T> {
  query: UseQueryResult<T>;
  /**
  What to say when an error has no message of its own.
  */
  errorTitle?: string;
  children: (data: T) => ReactNode;
}

/**
An error that may pass by itself: nothing answered (the browser's own
TypeError, or 0), or the server was down or busy.
*/
function canPass(error: Error | null): boolean {
  return (
    error instanceof TypeError ||
    (error instanceof ApiError && (error.status === 0 || error.status >= 500))
  );
}

/**
True once `isWaiting` has held for `SAY_AFTER`; false again as soon as it stops.
*/
function useHasWaitedLong(isWaiting: boolean): boolean {
  const [hasWaited, setHasWaited] = useState(false);
  useEffect(() => {
    if (!isWaiting) return;
    const timer = setTimeout(() => {
      setHasWaited(true);
    }, SAY_AFTER);
    return () => {
      clearTimeout(timer);
      setHasWaited(false);
    };
  }, [isWaiting]);
  return isWaiting && hasWaited;
}

/**
Asks again every `ASK_AGAIN_EVERY` while `isStuck` holds.
*/
function useAskAgain(isStuck: boolean, refetch: () => Promise<unknown>) {
  useEffect(() => {
    if (!isStuck) return;
    const timer = setInterval(() => {
      void refetch();
    }, ASK_AGAIN_EVERY);
    return () => {
      clearInterval(timer);
    };
  }, [isStuck, refetch]);
}

function Unreachable() {
  return (
    <Callout kind="attention" title="Cannot reach the server">
      Trying again.
    </Callout>
  );
}

/**
Renders the loading, error and data states of a query in that order, so a
page cannot forget one. The bug this exists for: an error branch placed
below a data guard, so a failed request spins forever.

A page is never blank for long. Offline (the query paused), waiting past
`SAY_AFTER`, or failed with a server that may come back, it says it cannot
reach the server, keeps what it last showed, and asks again by itself: on
reconnect (React Query) and every `ASK_AGAIN_EVERY`.
*/
export function QueryState<T>({
  query,
  errorTitle = 'Could not load',
  children,
}: QueryStateProperties<T>) {
  const isPaused = query.fetchStatus === 'paused';
  const isFetching = query.fetchStatus === 'fetching';
  const hasWaitedLong = useHasWaitedLong(query.isPending && isFetching);
  const isPassing = query.isError && canPass(query.error);
  useAskAgain(isPassing && !isFetching, query.refetch);
  const isAway = isPaused || hasWaitedLong || isPassing;

  // What it last showed stays. Success covers a route that answers nothing.
  if (query.isSuccess || query.isRefetchError) {
    const note = isAway ? (
      <Unreachable />
    ) : (
      query.isRefetchError && (
        <Callout kind="error" title={errorTitle}>
          {query.error.message}
        </Callout>
      )
    );
    if (note === false) return children(query.data);
    return (
      <Stack gap="md">
        {note}
        {children(query.data)}
      </Stack>
    );
  }
  if (isAway) return <Unreachable />;
  // On its way: a quiet space the size a spinner took, said only to a screen
  // reader. A board with many tiles fetching at once (a new reader, a slow
  // wall) stays still instead of filling with spinners.
  if (query.isPending) {
    return (
      <Box py="xl" role="status">
        <Box h={SPINNER} />
        <VisuallyHidden>Loading</VisuallyHidden>
      </Box>
    );
  }
  return (
    <Callout kind="error" title={errorTitle}>
      {query.error.message}
    </Callout>
  );
}
