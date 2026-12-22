import { Group, Loader, Stack } from '@mantine/core';
import { IconCircleCheck, IconCopy } from '@tabler/icons-react';
import { useEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { ApiError } from '@/lib/api';
import { useClock } from '@/lib/useClock';
import type { DeviceClaim } from '@/lib/wire';
import { useFinishClaim } from '@/shared/board';
import {
  Button,
  everyday,
  fitToScreen,
  Icon,
  Panel,
  Text,
  TextLink,
  ThemedMantine,
  Title,
} from '@/shared/ds';
import { Frame } from './ClaimFrame';
import { SetupFlow } from './SetupFlow';
import { useClaimState, useStartClaim } from './useClaim';

const MINUTE = 60_000;
const SECOND = 1000;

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

const COPIED_FOR = 2000;

/**
Puts text on the clipboard: the browser's API where it has one, a hidden
field and the old copy command where it does not (a screen on plain http).
Says it copied for a moment. The code is not a secret; the cookie is.
*/
function useCopy(text: string) {
  const [isCopied, setIsCopied] = useState(false);
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined);
  useEffect(
    () => () => {
      clearTimeout(timer.current);
    },
    [],
  );
  const copy = async () => {
    let isDone: boolean;
    try {
      await navigator.clipboard.writeText(text);
      isDone = true;
    } catch {
      const field = document.createElement('textarea');
      field.value = text;
      field.setAttribute('readonly', '');
      field.style.position = 'fixed';
      field.style.opacity = '0';
      document.body.append(field);
      field.select();
      try {
        // eslint-disable-next-line @typescript-eslint/no-deprecated -- the fallback for a page the clipboard API refuses
        isDone = document.execCommand('copy');
      } catch {
        isDone = false;
      }
      field.remove();
    }
    if (!isDone) return;
    setIsCopied(true);
    clearTimeout(timer.current);
    timer.current = setTimeout(() => {
      setIsCopied(false);
    }, COPIED_FOR);
  };
  return { isCopied, copy };
}

/**
The three plain steps for a person who has never done this.
*/
function Steps({ left }: { left: string }) {
  const steps = [
    'On a screen that is already signed in, open Admin, then Devices.',
    'Tap Add a device and type this code.',
    'This screen opens by itself.',
  ];
  return (
    <Panel kind="surface" p="xl" w="100%" maw="44rem">
      <Stack gap="sm">
        <Stack component="ol" gap="sm" m={0} p={0} style={{ listStyle: 'none' }}>
          {steps.map((step, index) => (
            <Group key={step} component="li" gap="md" wrap="nowrap" align="flex-start">
              <Text kind="strong" size="lg" aria-hidden>
                {index + 1}
              </Text>
              <Text size="lg">{step}</Text>
            </Group>
          ))}
        </Stack>
        <Text size="sm" tone="quiet">
          {left}
        </Text>
      </Stack>
    </Panel>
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
    if (start.isPending) return;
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
      <SetupFlow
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
        <Button size="xl" loading={start.isPending} onClick={ask}>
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
        <Button size="xl" loading={start.isPending} onClick={ask}>
          New code
        </Button>
      </Frame>
    );
  } else {
    body = (
      <Live
        code={held.code}
        left={minutesLeft(expiresAt - now)}
        onNew={ask}
        isBusy={start.isPending}
        foot={foot}
      />
    );
  }

  return <ThemedMantine surface={everyday}>{body}</ThemedMantine>;
}

/**
The code and what to do with it. "New code" is always here, quietly.
*/
function Live({
  code,
  left,
  onNew,
  isBusy,
  foot,
}: {
  code: string;
  left: string;
  onNew: () => void;
  isBusy: boolean;
  foot: ReactNode;
}) {
  const { isCopied, copy } = useCopy(code);
  return (
    <Frame foot={foot}>
      <Title order={2} ta="center">
        Add this screen
      </Title>
      <Code code={code} />
      <Group justify="center" gap="sm">
        <Button
          size="xl"
          leftSection={<Icon of={IconCopy} />}
          onClick={() => {
            void copy();
          }}
        >
          Copy code
        </Button>
        <Button kind="quiet" size="xl" loading={isBusy} onClick={onNew}>
          New code
        </Button>
        <Text size="sm" role="status" tone="quiet" miw="4rem">
          {isCopied ? 'Copied' : ''}
        </Text>
      </Group>
      <Steps left={left} />
      <Text size="sm" tone="quiet" ta="center">
        The first screen in this home? Tap First time? below.
      </Text>
    </Frame>
  );
}

const TOO_MANY = 429;
const DEFAULT_WAIT = 60;
