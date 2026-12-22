import { Component } from 'react';
import type { ErrorInfo, ReactNode } from 'react';
import { everyday } from '@/shared/ds/theme/presets';

interface Properties {
  children: ReactNode;
}

interface Held {
  hasFailed: boolean;
}

/*
The wall's Everyday look in plain CSS: the bundled fonts, the preset's page
color and the dark pill, light and dark by the browser's preference. No
provider, so nothing here can be what failed.
*/
const STYLE = `
.boundary { min-height: 100vh; display: flex; flex-direction: column; align-items: center;
  justify-content: center; gap: 1.5rem; text-align: center; padding: 1.5rem;
  font-family: 'Nunito Variable', system-ui, sans-serif; background: ${everyday.ground}; color: #1b1a24; }
.boundary h1 { font-family: 'Fredoka Variable', 'Nunito Variable', sans-serif; font-size: 2.25rem; margin: 0; }
.boundary button { font: inherit; font-weight: 700; font-size: 1.25rem; padding: 0.75rem 2rem;
  border: 0; border-radius: 999px; background: #1b1a24; color: #fff; cursor: pointer; }
@media (prefers-color-scheme: dark) {
  .boundary { background: #1f1e26; color: #f2f0fa; }
  .boundary button { background: #f2f0fa; color: #1b1a24; }
}`;

/**
The last thing between a fault and a blank page. It draws with no provider
and no design system, nothing that could be what failed. It says so and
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
      <div role="alert" className="boundary">
        <style>{STYLE}</style>
        <h1>This did not load</h1>
        <button
          type="button"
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
