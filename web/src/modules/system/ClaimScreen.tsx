import { Box, Center, Group, Loader, Stack } from '@mantine/core';
import { IconCircleCheck } from '@tabler/icons-react';
import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { ApiError } from '@/lib/api';
import { useClock } from '@/lib/useClock';
import type { DeviceClaim } from '@/lib/wire';
import { useFinishClaim } from '@/shared/board';
import { Button, fitToScreen, Icon, Text, TextLink, ThemedMantine, Title } from '@/shared/ds';
import { useClaimState, useStartClaim } from './useClaim';

const MINUTE = 60_000;
const SECOND = 1000;

/**
The whole glass for a browser that is not enrolled: one column in the
middle and a foot for the quiet way out. Nothing on it is the household's.
*/
function Frame({ children, foot }: { children: ReactNode; foot?: ReactNode }) {
  return (
    <Box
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

/**
The claim code read from across a room: two groups of four, in the display
face, with room between them in place of a dash.
*/
function Code({ code }: { code: string }) {
  const [first = '', second = ''] = code.split('-', 2);
  return (
    <Group
      gap="0.6em"
      justify="center"
      wrap="nowrap"
      aria-label={`Code ${first} ${second}`}
      role="group"
      style={{ fontSize: fitToScreen(260, 0.13), lineHeight: 1 }}
    >
      {[first, second].map((group) => (
        <Title
          key={group}
          order={1}
          fz="inherit"
          lh={1}
          style={{ letterSpacing: '0.08em', fontVariantNumeric: 'tabular-nums' }}
        >
          {group}
        </Title>
      ))}
    </Group>
  );
}

function minutesLeft(ms: number): string {
  return ms < MINUTE ? 'Less than a minute left' : `${String(Math.ceil(ms / MINUTE))} min left`;
}

/**
What the server says to wait, in words: "4 min" or "40 sec".
*/
function waitWords(ms: number): string {
  return ms < MINUTE
    ? `${String(Math.max(1, Math.ceil(ms / SECOND)))} sec`
    : `${String(Math.ceil(ms / MINUTE))} min`;
}

/**
A quiet way in for the first screen of a household. Setup is not built yet,
so it says so.
*/
function ComingSoon({ onBack }: { onBack: () => void }) {
  return (
    <Frame>
      <Title order={1} ta="center">
        Coming soon
      </Title>
      <Button size="xl" kind="soft" onClick={onBack}>
        Back
      </Button>
    </Frame>
  );
}

/**
The server's last word on the time and when this screen heard it, in this
screen's own milliseconds.
*/
export interface ServerClock {
  serverTime: string;
  readAt: number;
}

/**
What every browser that is not enrolled shows: a code for a parent to type
in Admin. It asks for one code when it opens and never again by itself; when
the code runs out it says so and waits for "New code". It reads no household
data, because it has none.
*/
export function ClaimScreen({ serverClock }: { serverClock?: ServerClock | undefined }) {
  const clock = useClock();
  // The code runs out on the server's clock. A wall's own clock may be wrong,
  // so time is the server's last word plus what this screen has counted since.
  const now = serverClock
    ? Date.parse(serverClock.serverTime) + (clock - serverClock.readAt)
    : clock;
  const start = useStartClaim();
  const finish = useFinishClaim();
  const [held, setHeld] = useState<DeviceClaim>();
  const [isFirstTime, setIsFirstTime] = useState(false);
  const [blocked, setBlocked] = useState<{ at: number; ms: number }>();
  const asked = useRef(false);

  const ask = () => {
    setBlocked(undefined);
    finish.reset();
    start.mutate(undefined, {
      onSuccess: (claim) => {
        setHeld(claim);
      },
      onError: (error) => {
        setHeld(undefined);
        if (error instanceof ApiError && error.status === TOO_MANY) {
          setBlocked({ at: clock, ms: (error.retryAfterSeconds ?? DEFAULT_WAIT) * SECOND });
        }
      },
    });
  };

  useEffect(() => {
    if (asked.current) return;
    asked.current = true;
    ask();
    // Asked once, when the screen opens.
    // eslint-disable-next-line react-hooks/exhaustive-deps -- a code is asked for on opening and on "New code" only
  }, []);

  const expiresAt = held ? Date.parse(held.expiresAt) : 0;
  const isLapsed = held !== undefined && now >= expiresAt;
  const state = useClaimState({
    code: held?.code ?? '',
    isOn: held !== undefined && !isLapsed && !finish.isPending && !finish.isSuccess,
    pollSeconds: held?.pollSeconds ?? 3,
  });
  const isClaimed = state.data?.state === 'claimed';
  const isGone = state.data?.state === 'gone';
  const finishedFor = useRef<string | undefined>(undefined);

  useEffect(() => {
    if (!isClaimed || held === undefined || finishedFor.current === held.code) return;
    finishedFor.current = held.code;
    finish.mutate();
  }, [isClaimed, held, finish]);

  const foot = (
    <TextLink
      href="#first-time"
      size="lg"
      kind="link"
      onClick={(event) => {
        event.preventDefault();
        setIsFirstTime(true);
      }}
    >
      First time?
    </TextLink>
  );

  let body: ReactNode;
  if (isFirstTime) {
    body = (
      <ComingSoon
        onBack={() => {
          setIsFirstTime(false);
        }}
      />
    );
  } else if (finish.isPending || finish.isSuccess) {
    body = (
      <Frame>
        <Icon of={IconCircleCheck} size="hero" tone="active" />
        <Title order={1} ta="center">
          Added
        </Title>
      </Frame>
    );
  } else if (blocked !== undefined) {
    const left = blocked.ms - (clock - blocked.at);
    body = (
      <Frame foot={foot}>
        <Title order={1} ta="center">
          Too many codes
        </Title>
        {left > 0 ? (
          <Text size="xl" tone="quiet">
            Try again in {waitWords(left)}
          </Text>
        ) : null}
        <Button size="xl" disabled={left > 0} onClick={ask}>
          New code
        </Button>
      </Frame>
    );
  } else if (start.isError) {
    body = (
      <Frame foot={foot}>
        <Title order={1} ta="center">
          No code
        </Title>
        <Text size="xl" tone="quiet">
          {start.error.message}
        </Text>
        <Button size="xl" onClick={ask}>
          New code
        </Button>
      </Frame>
    );
  } else if (held === undefined) {
    body = (
      <Frame>
        <Loader aria-label="Loading" />
      </Frame>
    );
  } else if (isLapsed || isGone || finish.isError) {
    body = (
      <Frame foot={foot}>
        <Title order={1} ta="center">
          Code ran out
        </Title>
        <Button size="xl" onClick={ask}>
          New code
        </Button>
      </Frame>
    );
  } else {
    body = (
      <Frame foot={foot}>
        <Title order={2} ta="center">
          Add this screen
        </Title>
        <Code code={held.code} />
        <Text
          ta="center"
          kind="strong"
          style={{ fontSize: fitToScreen(72, 0.3), lineHeight: 1.25, textWrap: 'balance' }}
        >
          Type it in Admin, Devices, Add a device
        </Text>
        <Text size="xl" tone="quiet">
          {minutesLeft(expiresAt - now)}
        </Text>
      </Frame>
    );
  }

  return <ThemedMantine surface="admin">{body}</ThemedMantine>;
}

const TOO_MANY = 429;
const DEFAULT_WAIT = 60;
