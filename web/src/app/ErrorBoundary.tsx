import { Stack } from '@mantine/core';
import { Component } from 'react';
import type { ErrorInfo, ReactNode } from 'react';
import { Button, everyday, ThemedMantine, Title } from '@/shared/ds';

interface Properties {
  children: ReactNode;
}

interface Held {
  hasFailed: boolean;
}

/**
The last thing between a fault and a blank page. It draws with the wall's
Everyday look and no server answer, says so, and offers to load the screen
again.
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
    if (!this.state.hasFailed) return this.props.children;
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
}
