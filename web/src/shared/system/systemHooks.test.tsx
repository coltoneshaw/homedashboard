import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { QueryState } from '@/shared/ui/QueryState';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { integrationList, settings } from '@/test/wireFixtures';
import { useIntegrations } from './useIntegrations';
import { useSettings } from './useSettings';

function Integrations() {
  const integrations = useIntegrations();
  return (
    <QueryState query={integrations}>
      {(list) => (
        <ul>
          {list.map((integration) => (
            <li key={integration.key}>
              {integration.name}: {integration.connected ? 'connected' : 'not connected'}
            </li>
          ))}
        </ul>
      )}
    </QueryState>
  );
}

function Household() {
  const household = useSettings();
  return (
    <QueryState query={household}>
      {(data) => (
        <p>
          {data.timezone}, dinner at {data.dinnerTime}
        </p>
      )}
    </QueryState>
  );
}

describe('useIntegrations', () => {
  it('gives each outside system and whether it is connected', async () => {
    stubApi({ 'GET /api/v1/integrations': () => json(integrationList()) });
    renderUi(<Integrations />, { theme: 'admin' });
    expect(await screen.findByText('Home Assistant: not connected')).toBeInTheDocument();
    expect(screen.getByText('Strava: not connected')).toBeInTheDocument();
  });
});

describe('useSettings', () => {
  it("gives the household's settings", async () => {
    stubApi({ 'GET /api/v1/settings': () => json(settings()) });
    renderUi(<Household />, { theme: 'admin' });
    expect(await screen.findByText('America/Chicago, dinner at 18:00')).toBeInTheDocument();
  });
});
