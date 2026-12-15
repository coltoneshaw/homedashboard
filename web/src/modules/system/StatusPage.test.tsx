import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { health } from '@/test/wireFixtures';
import { StatusPage } from './StatusPage';

describe('StatusPage', () => {
  it('shows what the API reports', async () => {
    stubApi({ 'GET /health': () => health({ version: 'v1.2.3' }) });
    renderUi(<StatusPage />);
    expect(await screen.findByText('Running')).toBeInTheDocument();
    expect(screen.getByText('v1.2.3')).toBeInTheDocument();
  });

  it('asks again when told to', async () => {
    let version = 'v1.2.3';
    stubApi({ 'GET /health': () => health({ version }) });
    renderUi(<StatusPage />);
    expect(await screen.findByText('v1.2.3')).toBeInTheDocument();

    version = 'v1.2.4';
    await userEvent.click(screen.getByRole('button', { name: 'Check again' }));
    expect(await screen.findByText('v1.2.4')).toBeInTheDocument();
  });

  it('says so when a dependency is down', async () => {
    stubApi({
      'GET /health': () =>
        Response.json(health({ status: 'degraded', database: 'unreachable' }), { status: 503 }),
    });
    renderUi(<StatusPage />);
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });

  // The error branch must render, not spin: the failure QueryState exists for.
  it('shows the server error instead of spinning', async () => {
    stubApi({
      'GET /health': () => refuse(500, 'internal error'),
    });
    renderUi(<StatusPage />);
    expect(await screen.findByRole('alert')).toHaveTextContent('internal error');
  });
});
