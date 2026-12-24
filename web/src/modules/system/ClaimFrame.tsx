import { Box, Center, Stack } from '@mantine/core';
import type { ReactNode } from 'react';

/**
The whole glass for a browser that is not enrolled: one column in the
middle and a foot for the quiet way out. Nothing on it is the household's.
*/
export function Frame({ children, foot }: { children: ReactNode; foot?: ReactNode }) {
  return (
    <Box
      component="main"
      style={{
        minHeight: '100vh',
        display: 'grid',
        gridTemplateRows: '1fr auto',
        background: 'var(--mantine-color-body)',
      }}
    >
      <Center p="lg">
        <Stack align="center" gap="lg" w="100%" maw="60rem">
          {children}
        </Stack>
      </Center>
      {foot ? (
        <Center pb="xl" pt="md">
          {foot}
        </Center>
      ) : null}
    </Box>
  );
}
