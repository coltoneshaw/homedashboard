import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MantineProvider } from '@mantine/core';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { ReactElement } from 'react';
import { describe, expect, it } from 'vitest';
import { apiJson } from '@/lib/api';
import { json, stubApi } from '@/test/renderUi';
import { session } from '@/test/wireFixtures';
import { SessionProvider } from './SessionProvider';
import { useSession } from './useSession';

function Who() {
  const current = useSession();
  return (
    <>
      <p>{current.authenticated ? `On ${current.deviceName ?? 'no device'}` : 'Not set up'}</p>
      <p>{current.canAdmin ? 'A parent' : 'Not a parent'}</p>
      <button
        type="button"
        onClick={() => {
          void apiJson('GET', '/people/details').catch(() => undefined);
        }}
      >
        Load
      </button>
    </>
  );
}

/**
The real thing, asking the server: no session handed in.
*/
function renderAsking(ui: ReactElement) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={client}>
      <MantineProvider env="test">
        <SessionProvider>{ui}</SessionProvider>
      </MantineProvider>
    </QueryClientProvider>,
  );
}

describe('SessionProvider', () => {
  it('shows a loader, then what the server says about this screen', async () => {
    stubApi();
    renderAsking(<Who />);
    expect(screen.getByLabelText('Loading')).toBeInTheDocument();
    expect(await screen.findByText('On Living room wall')).toBeInTheDocument();
  });

  it('passes on a screen that is not set up', async () => {
    stubApi({
      'GET /api/v1/session': () => json(session({ authenticated: false, kind: 'none' })),
    });
    renderAsking(<Who />);
    expect(await screen.findByText('Not set up')).toBeInTheDocument();
  });

  it('says so when the server cannot be reached, and tries again when asked', async () => {
    let isDown = true;
    stubApi({
      'GET /api/v1/session': () =>
        isDown ? json({ detail: 'The dashboard is starting' }, 503) : json(session()),
    });
    renderAsking(<Who />);
    expect(await screen.findByRole('alert')).toHaveTextContent('The dashboard is starting');

    isDown = false;
    await userEvent.click(screen.getByRole('button', { name: 'Try again' }));
    expect(await screen.findByText('On Living room wall')).toBeInTheDocument();
  });

  it('asks for the session again when any request is answered 401', async () => {
    let current = session({ kind: 'pin', personId: 1, role: 'parent', canAdmin: true });
    stubApi({
      'GET /api/v1/session': () => json(current),
      'GET /api/v1/people/details': () => json({ title: 'Unauthorized' }, 401),
    });
    renderAsking(<Who />);
    expect(await screen.findByText('A parent')).toBeInTheDocument();

    // The PIN session ran out on the server; the next request finds out.
    current = session();
    await userEvent.click(screen.getByRole('button', { name: 'Load' }));
    expect(await screen.findByText('Not a parent')).toBeInTheDocument();
  });
});
