import { Center, Loader } from '@mantine/core';
import { useEffect, useRef, useState } from 'react';
import { useLocation, useNavigate } from 'react-router';
import { useEnrollDevice } from '@/shared/board';
import { Button, everyday, Text, ThemedMantine, Title } from '@/shared/ds';
import { Frame } from './ClaimFrame';
import { tokenFromHash } from './tokenFromHash';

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
  const [token] = useState(() => tokenFromHash(location.hash));
  const sent = useRef(false);

  useEffect(() => {
    if (sent.current) return;
    sent.current = true;
    history.replaceState(null, '', '/enroll');
    void navigate('/enroll', { replace: true });
    if (token === '') return;
    enroll.mutate(token, {
      onSuccess: () => {
        void navigate('/today', { replace: true });
      },
    });
  }, [enroll, navigate, token]);

  if (token === '') {
    return (
      <ThemedMantine surface={everyday}>
        <Frame>
          <Title order={1} ta="center">
            This link has no code
          </Title>
          <Text tone="quiet">Open the whole link, or ask a parent for a new one.</Text>
          <Button
            size="xl"
            onClick={() => {
              void navigate('/', { replace: true });
            }}
          >
            Add this screen
          </Button>
        </Frame>
      </ThemedMantine>
    );
  }
  if (enroll.isError) {
    return (
      <ThemedMantine surface={everyday}>
        <Frame>
          <Title order={1} ta="center">
            This screen is not set up
          </Title>
          <Text tone="quiet">This link does not work. Ask a parent for a new link.</Text>
        </Frame>
      </ThemedMantine>
    );
  }
  return (
    <Center py="xl">
      <Loader aria-label="Loading" />
    </Center>
  );
}
