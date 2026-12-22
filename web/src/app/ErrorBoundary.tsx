import { Component } from 'react';
import type { ErrorInfo, ReactNode } from 'react';

interface Properties {
  children: ReactNode;
}

interface Held {
  hasFailed: boolean;
}

/**
The last thing between a fault and a blank page. It is plain on purpose: no
theme, no design system, nothing that could be what failed. It says so and
offers to load the screen again.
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
      <div
        role="alert"
        style={{
          minHeight: '100vh',
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'center',
          justifyContent: 'center',
          fontFamily: 'system-ui, sans-serif',
          textAlign: 'center',
        }}
      >
        <h1>This did not load</h1>
        <button
          type="button"
          style={{ fontSize: 'larger' }}
          onClick={() => {
            location.reload();
          }}
        >
          Try again
        </button>
      </div>
    );
  }
}
