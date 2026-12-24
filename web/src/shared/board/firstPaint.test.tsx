import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { qk } from '@/lib/queryKeys';
import { refuse, renderUi, stubApi } from '@/test/renderUi';
import { board, moduleList } from '@/test/wireFixtures';
import { ArrangeButton } from './ArrangeButton';
import { Board } from './Board';
import { BoardPage } from './BoardPage';
import { useBoardLayout } from './boardStore';
import { defineModule } from './module';
import { RegistryProvider } from './RegistryProvider';
import { defineWidget, noSettings } from './widget';
import { WidgetTile } from './WidgetTile';

const drawn: string[] = [];

const tileOf = (id: string, name: string) =>
  defineWidget({
    id,
    name,
    sizes: ['1x1'],
    parse: noSettings,
    Component: () => {
      drawn.push(id);
      return <WidgetTile label={name}>{`${name} tile`}</WidgetTile>;
    },
  });

const home = defineModule({
  id: 'home',
  name: 'Home',
  widgets: [tileOf('home.clock', 'Clock'), tileOf('home.money', 'Money')],
});

function HomeBoard() {
  const layout = useBoardLayout('home', {
    defaults: [
      { id: 'home.clock', widget: 'home.clock', size: '1x1' },
      { id: 'home.money', widget: 'home.money', size: '1x1' },
    ],
  });
  return (
    <RegistryProvider modules={[home]}>
      <ArrangeButton isArranging={false} onChange={() => undefined} layout={layout} />
      <Board layout={layout} />
    </RegistryProvider>
  );
}

const listed = [{ id: 'home', name: 'Home', about: '', isEnabled: true, isCore: false, pages: [] }];

describe("a board's first paint", () => {
  it('draws a quiet tile per placement, mounts no widget and offers no Arrange until the server says', () => {
    drawn.length = 0;
    stubApi({
      'GET /boards/{key}': () => board({ key: 'home', canArrange: true }),
      'GET /modules': () => new Promise<never>(() => undefined),
    });
    renderUi(<HomeBoard />);
    expect(screen.getAllByRole('status')).toHaveLength(2);
    expect(drawn).toEqual([]);
    expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: /Add/ })).not.toBeInTheDocument();
  });

  it.each([
    { who: 'a parent', widgets: ['home.clock', 'home.money'], shows: ['Clock tile', 'Money tile'] },
    { who: 'a kid', widgets: ['home.clock'], shows: ['Clock tile'] },
  ])('then draws only the tiles the server sent $who', async ({ widgets, shows }) => {
    drawn.length = 0;
    stubApi({
      'GET /boards/{key}': () => board({ key: 'home', canArrange: true }),
      'GET /modules': () => moduleList({ modules: listed, widgets }),
    });
    renderUi(<HomeBoard />);
    expect(await screen.findByText(shows[0] ?? '')).toBeInTheDocument();
    for (const name of ['Clock tile', 'Money tile']) {
      expect(screen.queryByText(name) !== null).toBe(shows.includes(name));
    }
    expect(new Set(drawn)).toEqual(new Set(widgets));
    expect(await screen.findByRole('button', { name: 'Arrange' })).toBeInTheDocument();
  });
});

describe('a page whose board the server does not send this reader', () => {
  it.each([
    {
      name: 'a 404 is Page not found, with no tile',
      answer: () => refuse(404, 'Not found.'),
      shows: 'Page not found',
      hides: 'Clock tile',
      mounted: [],
    },
    {
      name: 'an unarranged board draws its tiles',
      answer: () => board({ key: 'home' }),
      shows: 'Clock tile',
      hides: 'Page not found',
      mounted: ['home.clock'],
    },
  ])('$name', async ({ answer, shows, hides, mounted }) => {
    drawn.length = 0;
    stubApi({
      'GET /boards/{key}': answer,
      'GET /modules': () => moduleList({ modules: listed, widgets: ['home.clock'] }),
    });
    renderUi(
      <RegistryProvider modules={[home]}>
        <BoardPage
          board="home"
          title="Home"
          defaults={[{ id: 'home.clock', widget: 'home.clock', size: '1x1' }]}
        />
      </RegistryProvider>,
      { route: '/home' },
    );
    expect(await screen.findByText(shows)).toBeVisible();
    expect(screen.queryByText(hides)).toBeNull();
    // A tile is mounted only once the board has answered: a 404 reads nothing more.
    expect([...new Set(drawn)]).toEqual(mounted);
  });

  it('mounts no tile while the board is on its way', async () => {
    drawn.length = 0;
    stubApi({
      'GET /boards/{key}': () => new Promise<never>(() => undefined),
      'GET /modules': () => moduleList({ modules: listed, widgets: ['home.clock'] }),
    });
    const { client } = renderUi(<HomeBoard />);
    // The server's list has come, so the screen is waiting on the board alone.
    await waitFor(() => {
      expect(client.getQueryData(qk.modules.all())).toBeDefined();
    });
    expect(screen.getAllByRole('status')).toHaveLength(2);
    expect(drawn).toEqual([]);
  });
});
