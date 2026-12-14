import { Alert, Button, Center, Group, Loader, Stack, Text, Title } from '@mantine/core';
import { type ReactNode, useEffect, useEffectEvent, useRef, useState } from 'react';
import { useNavigate } from 'react-router';
import { useEnroll } from './useEnroll';

/**
The shortest token the server takes. Anything shorter is a link that was cut
off when it was copied, and is not worth a request.
*/
const MIN_TOKEN_LENGTH = 20;

/**
The token an enrol link carries after its `#`. It rides there because a
fragment is never sent to a server or written to its logs.
*/
function tokenFromAddress(): string {
  return location.hash.replace(/^#/, '').trim();
}

/**
Where an enrol link lands: it hands the link's token to the server, which
makes this browser a device, and then opens the wall. A link that is cut off,
used up or revoked says so and says what to do about it.
*/
export function EnrollPage() {
  const navigate = useNavigate();
  const enroll = useEnroll();
  const [token] = useState(tokenFromAddress);
  const isUsable = token.length >= MIN_TOKEN_LENGTH;

  const send = () => {
    enroll.mutate(
      { token },
      {
        onSuccess: () => {
          void navigate('/', { replace: true });
        },
      },
    );
  };
  const sendOnArrival = useEffectEvent(() => {
    // The token is in hand; take it out of the address bar and the history.
    history.replaceState(history.state, '', location.pathname);
    send();
  });
  // Once per visit, however many times the effect runs: a link is one request.
  const started = useRef(false);
  useEffect(() => {
    if (!isUsable || started.current) return;
    started.current = true;
    sendOnArrival();
  }, [isUsable]);

  if (!isUsable) {
    return (
      <Frame title="This link is not complete">
        <Text c="dimmed" ta="center">
          An enrol link ends in a long code after a # sign, and this one has none. Open the whole
          link, or scan the code a parent gets in Admin, under Devices and settings.
        </Text>
      </Frame>
    );
  }
  if (enroll.isError) {
    return (
      <Frame title="This screen could not be set up">
        <Alert color="red" role="alert">
          {enroll.error.message}
        </Alert>
        <Group justify="center">
          <Button variant="light" onClick={send}>
            Try again
          </Button>
        </Group>
      </Frame>
    );
  }
  return (
    <Frame title="Setting up this screen">
      <Center>
        <Loader aria-label="Setting up" />
      </Center>
    </Frame>
  );
}

interface FrameProperties {
  title: string;
  children: ReactNode;
}

function Frame({ title, children }: FrameProperties) {
  return (
    <Center h="100vh" p="md">
      <Stack gap="md" maw={520}>
        <Title order={1} size="h2" ta="center">
          {title}
        </Title>
        {children}
      </Stack>
    </Center>
  );
}
