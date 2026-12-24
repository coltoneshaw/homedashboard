import { Stack } from '@mantine/core';
import { Component, useEffect, useState } from 'react';
import type { ErrorInfo, ReactNode } from 'react';
import { api } from '@/lib/api';
import { Button, everyday, Text, ThemedMantine, Title } from '@/shared/ds';

interface Properties {
  children: ReactNode;
}

interface Held {
  hasFailed: boolean;
}

const RELOAD_AFTER = 10;
const RELOAD_LOG = 'wall.reloads';
const RELOADS_MOST = 3;
const RELOADS_WITHIN = 5 * 60_000;

/**
The moments, on this screen's clock, this tab reloaded itself after a fault in
the last five minutes. Kept for the tab only, so a closed tab starts clean.
*/
function recentReloads(): number[] {
  try {
    const kept: unknown = JSON.parse(sessionStorage.getItem(RELOAD_LOG) ?? '[]');
    const since = Date.now() - RELOADS_WITHIN;
    return Array.isArray(kept)
      ? kept.filter((at): at is number => typeof at === 'number' && at > since)
      : [];
  } catch {
    return [];
  }
}

function noteReload() {
  try {
    sessionStorage.setItem(RELOAD_LOG, JSON.stringify([...recentReloads(), Date.now()]));
  } catch {
    // A tab that keeps nothing cannot count, so it loads again by hand only.
  }
}

const ASK_AGAIN = 10_000;
const ANSWER_WITHIN = 5000;

/**
Whether the server answers right now. Reloading while it does not would swap
this screen for the browser's own "cannot connect" page, which never comes back
by itself. Any answer counts, "degraded" too: the page is served by the same
server, and a reload will draw. Nothing answering within five seconds counts as
no answer.
*/
async function isServerUp(): Promise<boolean> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const silence = new Promise<never>((_resolve, reject) => {
    timer = setTimeout(() => {
      reject(new Error('The server did not answer.'));
    }, ANSWER_WITHIN);
  });
  try {
    await Promise.race([api('GET /health'), silence]);
    return true;
  } catch {
    return false;
  } finally {
    clearTimeout(timer);
  }
}

function modeOf(isTapped: boolean, isDue: boolean): 'tap' | 'auto' | 'count' {
  if (isTapped) return 'tap';
  return isDue ? 'auto' : 'count';
}

/**
What the fault screen says, and its countdown. A wall nobody is standing at
asks the server after ten seconds and loads itself again if it answers. Three
reloads in five minutes and it stops and waits for a tap, so a fault that
comes straight back cannot loop. When the server does not answer it says so,
keeps the screen and asks again every ten seconds, without spending a try.
Try again asks the same way.
*/
function Fault() {
  const [isAuto] = useState(() => recentReloads().length < RELOADS_MOST);
  const [left, setLeft] = useState(RELOAD_AFTER);
  const [isTapped, setIsTapped] = useState(false);
  const [isWaiting, setIsWaiting] = useState(false);
  // Counting down, asking on its own after the count, or asking for a tap.
  const isDue = isAuto && left <= 0;
  const mode = modeOf(isTapped, isDue);
  useEffect(() => {
    if (!isAuto || mode !== 'count') return;
    const tick = setInterval(() => {
      setLeft((was) => was - 1);
    }, 1000);
    return () => {
      clearInterval(tick);
    };
  }, [isAuto, mode]);
  useEffect(() => {
    if (mode === 'count') return;
    let isGone = false;
    let again: ReturnType<typeof setTimeout> | undefined;
    const ask = async () => {
      const isUp = await isServerUp();
      if (isGone) return;
      if (isUp) {
        if (mode === 'auto') noteReload();
        location.reload();
        return;
      }
      setIsWaiting(true);
      again = setTimeout(() => {
        void ask();
      }, ASK_AGAIN);
    };
    void ask();
    return () => {
      isGone = true;
      clearTimeout(again);
    };
  }, [mode]);
  return (
    <ThemedMantine surface={everyday}>
      <Stack
        role="alert"
        align="center"
        justify="center"
        gap="xl"
        p="lg"
        mih="100vh"
        bg="var(--mantine-color-body)"
      >
        <Title order={1} ta="center">
          This did not load
        </Title>
        {isWaiting ? (
          <Text size="xl" ta="center">
            Waiting for the server
          </Text>
        ) : null}
        {mode === 'count' && isAuto ? (
          <Text size="xl" ta="center">{`Loading again in ${String(Math.max(left, 0))}`}</Text>
        ) : null}
        <Button
          size="xl"
          onClick={() => {
            setIsTapped(true);
          }}
        >
          Try again
        </Button>
      </Stack>
    </ThemedMantine>
  );
}

/**
The last thing between a fault and a blank page. It draws with the wall's
Everyday look and no server answer, says so, and offers to load the screen
again, by itself after ten seconds.
*/
export class ErrorBoundary extends Component<Properties, Held> {
  static getDerivedStateFromError(): Held {
    return { hasFailed: true };
  }

  override state: Held = { hasFailed: false };

  override componentDidCatch(error: Error, info: ErrorInfo) {
    console.error(error, info.componentStack);
  }

  override render() {
    return this.state.hasFailed ? <Fault /> : this.props.children;
  }
}
