import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { health } from '@/test/wireFixtures';
import { HealthBadge } from './HealthBadge';

describe('HealthBadge', () => {
  it('says the API is fine when it is', async () => {
    stubApi({ 'GET /api/v1/health': () => json(health()) });
    renderUi(<HealthBadge />, { theme: 'admin' });
    expect(await screen.findByText('API ok')).toBeInTheDocument();
  });

  it('says so when the database is not', async () => {
    stubApi({
      'GET /api/v1/health': () => json(health({ status: 'degraded', database: 'down' })),
    });
    renderUi(<HealthBadge />, { theme: 'admin' });
    expect(await screen.findByText('API degraded')).toBeInTheDocument();
  });

  it('says so when the API cannot be reached', async () => {
    stubApi({
      'GET /api/v1/health': () => new Response('', { status: 502, statusText: 'Bad Gateway' }),
    });
    renderUi(<HealthBadge />, { theme: 'admin' });
    expect(await screen.findByText('API down')).toBeInTheDocument();
  });
});
