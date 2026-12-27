import { useMantineTheme } from '@mantine/core';
import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { moduleList, theme, themeLook, themes as themeList } from '@/test/wireFixtures';
import { renderUi, stubApi } from '@/test/renderUi';
import { presets } from '@/shared/ds';
import { Screen } from './Screen';
import { tryTheme } from './triedTheme';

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
  themes: [
    { key: 'everyday', isCustom: false },
    { key: 'christmas', isCustom: false },
  ],
});

const longName = 'N'.repeat(90);
const trial = (value: string) => `?trial=${encodeURIComponent(value)}`;
const framed = (isFramed: boolean) => {
  // eslint-disable-next-line unicorn/prefer-global-this -- the frame is a Window, as top is
  const alone = self;
  vi.spyOn(globalThis, 'top', 'get').mockReturnValue(isFramed ? ({} as Window) : alone);
};

describe('the wall theme', () => {
  beforeEach(() => {
    localStorage.clear();
  });

  it('is the one the server says is on', async () => {
    stubApi({
      'GET /themes': () => themes('christmas'),
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: [] }),
    });
    renderWall();
    expect(await screen.findByText('Drawn as Christmas')).toBeVisible();
  });

  it('is Everyday with no server, and for a theme this build cannot draw', async () => {
    renderWall();
    expect(screen.getByText('Drawn as Everyday')).toBeVisible();

    stubApi({
      'GET /themes': () => themes('retired-theme'),
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: [] }),
    });
    renderWall();
    expect(await screen.findAllByText('Drawn as Everyday')).toHaveLength(2);
  });

  it('opens in the theme this screen last drew, while the server answers', async () => {
    stubApi({
      'GET /themes': () => themes('christmas'),
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: [] }),
    });
    renderWall();
    expect(await screen.findByText('Drawn as Christmas')).toBeVisible();

    // The next visit: Christmas at once, before any answer.
    stubApi({});
    renderWall();
    expect(screen.getAllByText('Drawn as Christmas')).toHaveLength(2);
  });

  it('is a custom theme drawn with its own look, and a broken one as the preset it copied', async () => {
    const look = {
      ground: '#fff9e8',
      primary: Array.from({ length: 10 }, () => '#2b3a67'),
      accent: Array.from({ length: 10 }, () => '#9be7b8'),
      active: Array.from({ length: 10 }, () => '#14585c'),
      decoration: 'none' as const,
    };
    stubApi({
      'GET /themes': () =>
        themeList({
          active: 'custom-1',
          shown: 'custom-1',
          themes: [
            theme({ key: 'everyday', isCustom: false }),
            theme({ key: 'custom-1', isCustom: true, name: 'Ours', copiedFrom: 'christmas', look }),
          ],
        }),
    });
    renderWall();
    expect(await screen.findByText('Drawn as Ours')).toBeVisible();
  });

  it('is the preset a custom theme was copied from when its look is broken', async () => {
    stubApi({
      'GET /themes': () =>
        themeList({
          active: 'custom-1',
          shown: 'custom-1',
          themes: [
            theme({ key: 'everyday', isCustom: false }),
            theme({
              key: 'custom-1',
              isCustom: true,
              name: 'Ours',
              copiedFrom: 'christmas',
              look: themeLook({
                ground: 'x',
                primary: [],
                accent: [],
                active: [],
                decoration: 'none' as const,
              }),
            }),
          ],
        }),
    });
    renderWall();
    expect(await screen.findByText('Drawn as Christmas')).toBeVisible();
  });

  describe('a look tried in the address', () => {
    const look = {
      ground: '#fff9e8',
      primary: Array.from({ length: 10 }, () => '#2b3a67'),
      accent: Array.from({ length: 10 }, () => '#9be7b8'),
      active: Array.from({ length: 10 }, () => '#14585c'),
      decoration: 'none',
    };
    afterEach(() => {
      vi.restoreAllMocks();
      history.replaceState(null, '', '/');
    });

    it.each([
      {
        what: 'in a frame, valid',
        inFrame: true,
        search: trial(JSON.stringify({ name: 'Tried', look })),
        drawn: 'Tried',
      },
      {
        what: 'on its own, ignored',
        inFrame: false,
        search: trial(JSON.stringify({ name: 'Tried', look })),
        drawn: 'Christmas',
      },
      {
        what: 'in a frame, bad JSON',
        inFrame: true,
        search: trial('{"name":"Tri'),
        drawn: 'Christmas',
      },
      {
        what: 'in a frame, partial look',
        inFrame: true,
        search: trial(JSON.stringify({ name: 'Tried', look: { ground: '#fff' } })),
        drawn: 'Christmas',
      },
      {
        what: 'in a frame, a long name is cut to the server limit',
        inFrame: true,
        search: trial(JSON.stringify({ name: longName, look })),
        drawn: longName.slice(0, 40),
      },
    ])('$what', async ({ inFrame, search, drawn }) => {
      framed(inFrame);
      history.replaceState(null, '', `/today${search}`);
      stubApi({
        'GET /themes': () => themes('christmas'),
        'GET /modules': () => moduleList(),
        'GET /notices': () => ({ notices: [] }),
      });
      renderWall();
      expect(await screen.findByText(`Drawn as ${drawn}`)).toBeVisible();
    });
  });
});

describe('a theme tried on this screen', () => {
  beforeEach(() => {
    localStorage.clear();
    stubApi({
      'GET /themes': () => themes('everyday'),
      'GET /modules': () => moduleList(),
      'GET /notices': () => ({ notices: [] }),
    });
  });

  it("is drawn over the server's answer until Back to my theme, and is never saved", async () => {
    const christmas = presets.find((preset) => preset.key === 'christmas');
    if (!christmas) throw new Error('no christmas preset');
    renderWall();
    expect(await screen.findByText('Drawn as Everyday')).toBeVisible();

    act(() => {
      tryTheme(christmas);
    });
    expect(await screen.findByText('Drawn as Christmas')).toBeVisible();
    expect(screen.getByText('Trying Christmas on this screen only')).toBeVisible();
    expect(localStorage.getItem('wall.theme')).not.toBe('christmas');

    await userEvent.click(screen.getByRole('button', { name: 'Back to my theme' }));
    expect(await screen.findByText('Drawn as Everyday')).toBeVisible();
    expect(screen.queryByText(/on this screen only/)).toBeNull();
  });
});
