import { Box, VisuallyHidden } from '@mantine/core';
import type { UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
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
*/
export function QueryState<T>({
  query,
  errorTitle = 'Could not load',
  children,
}: QueryStateProperties<T>) {
  // On its way: a quiet space the size a spinner took, said only to a screen
  // reader. A board with many tiles fetching at once (a new reader, a slow
  // wall) stays still instead of filling with spinners.
  if (query.isPending) {
    return (
      <Box py="xl" role="status" aria-label="Loading">
        <Box h={SPINNER} />
        <VisuallyHidden>Loading</VisuallyHidden>
      </Box>
    );
  }
  if (query.isError) {
    return (
      <Callout kind="error" title={errorTitle}>
        {query.error.message}
      </Callout>
    );
  }
  return children(query.data);
}
