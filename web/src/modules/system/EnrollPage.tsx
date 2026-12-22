import { Center, Loader, Stack } from '@mantine/core';
import { useEffect, useRef, useState } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { useEnrollDevice } from '@/shared/board';
import { Text, Title } from '@/shared/ds';

/**
Where the link `homedashboard device add` prints lands: it enrolls this
browser and opens the wall. The token rides after the `#`, so the server
never sees it in an address; it is taken off the address at once, before
anything is sent, so it is in neither the address bar nor the history.
*/
export function EnrollPage() {
  const location = useLocation();
  const navigate = useNavigate();
  const enroll = useEnrollDevice();
  const [token] = useState(() => location.hash.replace(/^#/, ''));
  const sent = useRef(false);

  useEffect(() => {
    if (sent.current) return;
    sent.current = true;
    void navigate('/enroll', { replace: true });
    if (token === '') return;
    enroll.mutate(token, {
      onSuccess: () => {
        void navigate('/today', { replace: true });
      },
    });
  }, [enroll, navigate, token]);

  if (token === '' || enroll.isError) {
    return (
      <Stack align="center" mt="xl">
        <Title order={2}>This screen is not set up</Title>
        <Text tone="quiet">This link does not work. Ask a parent for a new link.</Text>
      </Stack>
    );
  }
  return (
    <Center py="xl">
      <Loader aria-label="Loading" />
    </Center>
  );
}
