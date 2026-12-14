import { Alert, Button, Center, Loader, Stack } from '@mantine/core';
import { useQueryClient } from '@tanstack/react-query';
import { type ReactNode, useEffect } from 'react';
import { onUnauthorized } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { Session } from '@/lib/wire';
import { SessionContext } from './sessionContext';
import { useSessionQuery } from './useSessionQuery';

interface SessionProviderProperties {
  /**
  A session to start from instead of asking the server. Tests pass one.
  */
  initial?: Session | undefined;
  children: ReactNode;
}

/**
Asks the server who this screen is and holds the answer for everything below.
Nothing below renders until there is an answer, so no screen has to handle
"session still loading".
*/
export function SessionProvider({ initial, children }: SessionProviderProperties) {
  const client = useQueryClient();
  const query = useSessionQuery(initial);

  // A 401 anywhere means the device token or PIN session is gone. Asking for
  // the session again is what moves the screen to what it may still show.
  useEffect(
    () =>
      onUnauthorized(() => {
        void client.invalidateQueries({ queryKey: qk.session.all() });
      }),
    [client],
  );

  if (query.data === undefined) {
    if (query.isError) {
      return (
        <Center h="100vh" p="md">
          <Stack align="center">
            <Alert color="red" title="Could not reach the dashboard" role="alert">
              {query.error.message}
            </Alert>
            <Button
              variant="light"
              onClick={() => {
                void query.refetch();
              }}
            >
              Try again
            </Button>
          </Stack>
        </Center>
      );
    }
    return (
      <Center h="100vh">
        <Loader aria-label="Loading" />
      </Center>
    );
  }

  const value = {
    session: query.data,
    clockOffsetMs: Date.parse(query.data.serverTime) - query.dataUpdatedAt,
  };
  return <SessionContext value={value}>{children}</SessionContext>;
}
