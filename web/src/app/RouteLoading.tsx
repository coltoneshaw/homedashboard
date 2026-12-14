import { Center, Loader } from '@mantine/core';

/**
Shown for the moment between the shell arriving and the first page's code
arriving.
*/
export function RouteLoading() {
  return (
    <Center h="100vh">
      <Loader aria-label="Loading" />
    </Center>
  );
}
