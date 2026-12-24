import { Stack } from '@mantine/core';
import { Component, useEffect, useState } from 'react';
import type { ErrorInfo, ReactNode } from 'react';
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

/**
What the fault screen says, and its countdown. A wall nobody is standing at
loads itself again after ten seconds. Three tries in five minutes and it stops
and waits for a tap, so a fault that comes straight back cannot loop.
*/
function Fault() {
  const [isAuto] = useState(() => recentReloads().length < RELOADS_MOST);
  const [left, setLeft] = useState(RELOAD_AFTER);
  useEffect(() => {
    if (!isAuto) return;
    const tick = setInterval(() => {
      setLeft((was) => was - 1);
    }, 1000);
    return () => {
      clearInterval(tick);
    };
  }, [isAuto]);
  useEffect(() => {
    if (!isAuto || left > 0) return;
    noteReload();
    location.reload();
  }, [isAuto, left]);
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
        {isAuto ? (
          <Text size="xl" ta="center">{`Loading again in ${String(Math.max(left, 0))}`}</Text>
        ) : null}
        <Button
          size="xl"
          onClick={() => {
            location.reload();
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
