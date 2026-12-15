import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { health } from '@/test/wireFixtures';
import { StatusPage } from './StatusPage';

describe('StatusPage', () => {
  it('shows what the API reports', async () => {
    stubApi({ 'GET /api/v1/health': () => json(health({ version: 'v1.2.3' })) });
    renderUi(<StatusPage />);
    expect(await screen.findByText('Running')).toBeInTheDocument();
    expect(screen.getByText('v1.2.3')).toBeInTheDocument();
  });

  it('asks again when told to', async () => {
    let version = 'v1.2.3';
    stubApi({ 'GET /api/v1/health': () => json(health({ version })) });
    renderUi(<StatusPage />);
    expect(await screen.findByText('v1.2.3')).toBeInTheDocument();

    version = 'v1.2.4';
    await userEvent.click(screen.getByRole('button', { name: 'Check again' }));
    expect(await screen.findByText('v1.2.4')).toBeInTheDocument();
  });

  it('says so when a dependency is down', async () => {
    stubApi({
      'GET /api/v1/health': () =>
        json(health({ status: 'degraded', database: 'unreachable' }), 503),
    });
    renderUi(<StatusPage />);
    expect(await screen.findByRole('alert')).toBeInTheDocument();
  });

  // The error branch must render, not spin: the failure QueryState exists for.
  it('shows the server error instead of spinning', async () => {
    stubApi({
      'GET /api/v1/health': () =>
        json({ title: 'Internal Server Error', detail: 'internal error' }, 500),
    });
    renderUi(<StatusPage />);
    expect(await screen.findByRole('alert')).toHaveTextContent('internal error');
  });
});
