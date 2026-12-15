import { useMantineTheme } from '@mantine/core';
import { screen } from '@testing-library/react';
import { beforeEach, describe, expect, it } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { Screen } from './Screen';

/**
Says which theme the screen around it was drawn with.
*/
function ThemeName() {
  const preset = useMantineTheme().other.preset;
  return <p>{`Drawn as ${preset?.name ?? 'nothing'}`}</p>;
}

function renderWall() {
  renderUi(
    <Screen active="/today" header={<h1>Today</h1>}>
      <ThemeName />
    </Screen>,
    { route: '/today' },
  );
}

const themes = (active: string) => ({
  active,
  shown: '',
  themes: [{ key: 'everyday' }, { key: 'christmas' }],
});

describe('the wall theme', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('is the one the server says is on', async () => {
    stubApi({
      'GET /api/v1/themes': () => json(themes('christmas')),
      'GET /api/v1/modules': () => json({ modules: [] }),
      'GET /api/v1/notices': () => json({ notices: [] }),
    });
    renderWall();
    expect(await screen.findByText('Drawn as Christmas')).toBeVisible();
  });

  it('is Everyday with no server, and for a theme this build cannot draw', async () => {
    renderWall();
    expect(screen.getByText('Drawn as Everyday')).toBeVisible();

    stubApi({
      'GET /api/v1/themes': () => json(themes('retired-theme')),
      'GET /api/v1/modules': () => json({ modules: [] }),
      'GET /api/v1/notices': () => json({ notices: [] }),
    });
    renderWall();
    expect(await screen.findAllByText('Drawn as Everyday')).toHaveLength(2);
  });

  it('opens in the theme this screen last drew, while the server answers', async () => {
    stubApi({
      'GET /api/v1/themes': () => json(themes('christmas')),
      'GET /api/v1/modules': () => json({ modules: [] }),
      'GET /api/v1/notices': () => json({ notices: [] }),
    });
    renderWall();
    expect(await screen.findByText('Drawn as Christmas')).toBeVisible();

    // The next visit: Christmas at once, before any answer.
    stubApi({});
    renderWall();
    expect(screen.getAllByText('Drawn as Christmas')).toHaveLength(2);
  });
});
