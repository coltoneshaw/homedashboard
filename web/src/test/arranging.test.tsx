import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { Text } from '@/shared/ds';
import { defineModule, useBoardLayout } from '@/shared/board';
import { renderModule } from './renderModule';
import { refuse, stubApi } from './stubApi';
import { renderUi } from './renderUi';
import { board } from './wireFixtures';

function Probe({ boardKey }: { boardKey: string }) {
  const layout = useBoardLayout(boardKey, { defaults: [] });
  return <Text>{layout.canArrange ? 'Arrange on' : 'Arrange off'}</Text>;
}

const probe = defineModule({
  id: 'probe',
  name: 'Probe',
  routes: [
    { path: '/probe/today', Component: () => <Probe boardKey="today" /> },
    { path: '/probe/mine', Component: () => <Probe boardKey="me.1" /> },
    { path: '/probe/finn', Component: () => <Probe boardKey="me.3" /> },
  ],
});

describe('who can arrange, on the quiet test server', () => {
  it.each([
    { who: 'parent', at: '/probe/today', sees: 'Arrange on' },
    { who: 'parent', at: '/probe/finn', sees: 'Arrange on' },
    { who: 'kid', at: '/probe/today', sees: 'Arrange off' },
    { who: 'kid', at: '/probe/finn', sees: 'Arrange on' },
    { who: 'kid', at: '/probe/mine', sees: 'Arrange off' },
    { who: 'wall', at: '/probe/today', sees: 'Arrange off' },
    { who: 'wall', at: '/probe/finn', sees: 'Arrange off' },
    { who: 'nobody', at: '/probe/today', sees: 'Arrange off' },
  ] as const)('$who at $at sees $sees', async ({ who, at, sees }) => {
    renderModule(probe, { at, who });
    expect(await screen.findByText(sees)).toBeVisible();
  });
});

describe('a board the server refuses', () => {
  it.each([401, 403, 423, 500])('never turns Arrange on after a %i', async (status) => {
    stubApi({ 'GET /boards/{key}': () => refuse(status, 'No.') });
    renderUi(<Probe boardKey="today" />);
    expect(await screen.findByText('Arrange off')).toBeVisible();
  });

  it('never turns Arrange on when the request fails outright', async () => {
    stubApi({
      'GET /boards/{key}': () => {
        throw new TypeError('Failed to fetch');
      },
    });
    renderUi(<Probe boardKey="today" />);
    expect(await screen.findByText('Arrange off')).toBeVisible();
  });

  it('answers canArrange itself when the server says so', async () => {
    stubApi({ 'GET /boards/{key}': () => board({ canArrange: true }) });
    renderUi(<Probe boardKey="today" />);
    expect(await screen.findByText('Arrange on')).toBeVisible();
  });
});
