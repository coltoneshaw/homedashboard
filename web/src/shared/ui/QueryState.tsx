import { Alert, Center, Loader } from '@mantine/core';
import type { UseQueryResult } from '@tanstack/react-query';
import type { ReactNode } from 'react';
import { cx } from '@/shared/wall/cx';
import classes from './QueryState.module.css';

interface QueryStateProperties<T> {
  query: UseQueryResult<T>;
  /**
  What to say when an error has no message of its own.
  */
  errorTitle?: string;
  /**
  `wall` draws the loading and error states in the Blocks style, for anything
  inside the wall. `admin` is plain Mantine.
  */
  variant?: 'admin' | 'wall';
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
  variant = 'admin',
  children,
}: QueryStateProperties<T>) {
  if (query.isPending) {
    if (variant === 'wall') {
      return (
        <p role="status" className={cx(classes, 'loading')}>
          Loading…
        </p>
      );
    }
    return (
      <Center py="xl">
        <Loader aria-label="Loading" />
      </Center>
    );
  }
  if (query.isError) {
    if (variant === 'wall') {
      return (
        <div role="alert" className={cx(classes, 'error')}>
          <strong className={cx(classes, 'errorTitle')}>{errorTitle}</strong>
          <span>{query.error.message}</span>
        </div>
      );
    }
    return (
      <Alert color="red" title={errorTitle} role="alert">
        {query.error.message}
      </Alert>
    );
  }
  return children(query.data);
}
