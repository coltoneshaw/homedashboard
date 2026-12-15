import { Center, Loader } from '@mantine/core';
import type { UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { Callout } from '@/shared/ds';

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
  if (query.isPending) {
    return (
      <Center py="xl">
        <Loader aria-label="Loading" />
      </Center>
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
