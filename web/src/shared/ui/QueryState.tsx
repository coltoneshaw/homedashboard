import { Box, Stack, VisuallyHidden } from '@mantine/core';
import type { UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { canPass } from '@/lib/serverAway';
import { Callout } from '@/shared/ds';

/**
The height Mantine's spinner took, so the space waiting holds is the same.
*/
const SPINNER = 36;

interface QueryStateProperties<T> {
  query: UseQueryResult<T>;
  /**
  What to say when an error has no message of its own.
  */
  errorTitle?: string;
  children: (data: T) => ReactNode;
}

/**
Renders the loading, error and data states of a query in that order, so a
page cannot forget one. The bug this exists for: an error branch placed
below a data guard, so a failed request spins forever.

While the server cannot be reached (a read that failed in a way that may
pass), it stays quiet and keeps what it last showed: the shell says it once
(`useIsServerAway`) and asks again.
*/
export function QueryState<T>({
  query,
  errorTitle = 'Could not load',
  children,
}: QueryStateProperties<T>) {
  const isPassing = query.isError && canPass(query.error);
  // What it last showed stays. Success covers a route that answers nothing.
  if (query.isSuccess || query.isRefetchError) {
    if (isPassing || !query.isRefetchError) return children(query.data);
    return (
      <Stack gap="md">
        <Callout kind="error" title={errorTitle}>
          {query.error.message}
        </Callout>
        {children(query.data)}
      </Stack>
    );
  }
  // On its way, or waiting for the server to answer again: a quiet space the size a spinner took, said only to a screen
  // reader. A board with many tiles fetching at once (a new reader, a slow
  // wall) stays still instead of filling with spinners.
  if (isPassing || query.isPending) {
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
