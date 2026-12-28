import { Box } from '@mantine/core';
import { useIsServerAway } from '@/lib/serverAway';
import { Callout } from '@/shared/ds';

/**
The line a shell draws once while it cannot reach the server.
*/
export function AwayLine() {
  return <Callout kind="info" title="Cannot reach the server. Trying again." />;
}

/**
At the top of a shell's content that has no alert band (Admin): the line
while the server cannot be reached, and nothing otherwise.
*/
export function ServerAway() {
  const isAway = useIsServerAway();
  if (!isAway) return null;
  return (
    <Box mb="md">
      <AwayLine />
    </Box>
  );
}
