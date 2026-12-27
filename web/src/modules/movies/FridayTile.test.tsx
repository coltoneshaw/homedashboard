import { fireEvent, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { TileSize } from '@/shared/ds';
import { Page, defineModule } from '@/shared/board';
import type { Film, Friday, FridayInput } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { filmDetail, session } from '@/test/wireFixtures';
import { FridayTile } from './FridayTile';
import { moviesModule } from './module';
import { fridayWidget } from './widgets';

const user = userEvent.setup({ delay: null });

/**
A promise held shut until `open` is called.
*/
function gate() {
  const door: { open: () => void } = { open: () => undefined };
  const promise = new Promise<void>((resolve) => {
    door.open = resolve;
  });
  return {
    promise,
    open: () => {
      door.open();
    },
  };
}

const films = (count: number): Film[] =>
  Array.from({ length: count }, (_, place) => {
    const { overview: _overview, ...film } = filmDetail({
      id: 200 + place,
      title: `Home film ${String(200 + place)}`,
      state: 'home',
    });
    return film;
  });

function mount(
  answer: () => Friday | Response,
  extra: Record<string, unknown> = {},
  who: 'parent' | 'kid' | 'wall' = 'parent',
) {
  const picks: FridayInput[] = [];
  renderModule(moviesModule, {
    at: '/movies',
    who,
    api: {
      'GET /movies/friday': answer,
      'GET /movies/films': ({ query }: { query: URLSearchParams }) => {
        return { films: query.get('shelf') === 'friday' ? films(3) : [], kept: false };
      },
      'PUT /movies/friday': ({ body }: { body: FridayInput }) => {
        picks.push(body);
        return { on: '2026-12-25', isPicked: true, film: filmDetail({ id: body.filmId }) };
      },
      'POST /session/face': () => session({ kind: 'pin', personId: 3, role: 'kid' }),
      ...extra,
    },
  });
  return { picks };
}

describe('the Friday tile', () => {
  it.each([
    {
      name: 'a picked film names the film and who picked it',
      friday: { on: '2026-12-25', isPicked: true, film: filmDetail(), pickedBy: 1 },
      shown: 'The Night Kite',
      button: 'Change the film',
    },
    {
      name: 'a pick this reader may not see says a film is picked and no more',
      friday: { on: '2026-12-25', isPicked: true },
      shown: 'A film is picked',
      button: 'Change the film',
    },
    {
      name: 'nothing picked asks for a pick',
      friday: { on: '2026-12-25', isPicked: false },
      shown: 'No film picked yet',
      button: 'Pick a film',
    },
  ] as const)('$name', async ({ friday, shown, button }) => {
    mount(() => friday);
    expect(await screen.findByRole('heading', { name: shown })).toBeVisible();
    expect(screen.getByRole('button', { name: button })).toBeVisible();
    if (shown !== 'The Night Kite') expect(screen.queryByText('The Night Kite')).toBeNull();
  });

  it.each([
    { name: 'a poster fills the tile', posterVersion: 'a1b2c3', isFilled: true },
    { name: 'no poster draws the tile as before', posterVersion: undefined, isFilled: false },
  ])('$name, and a press opens the film', async ({ posterVersion, isFilled }) => {
    const { posterVersion: _kept, ...film } = filmDetail();
    mount(
      () => ({
        on: '2026-12-25',
        isPicked: true,
        film: posterVersion === undefined ? film : { ...film, posterVersion },
        pickedBy: 1,
      }),
      { 'GET /movies/films/{id}': () => filmDetail() },
    );
    expect(await screen.findByRole('heading', { name: 'The Night Kite' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Change the film' })).toBeVisible();
    const open = screen.getByRole('button', { name: 'Open The Night Kite' });
    expect(open.closest('[style*="--tile-picture"]') !== null).toBe(isFilled);
    await user.click(open);
    expect(await screen.findByRole('dialog', { name: 'The Night Kite' })).toBeVisible();
  });

  it('draws the plain look when the promised poster does not load', async () => {
    mount(() => ({
      on: '2026-12-25',
      isPicked: true,
      film: { ...filmDetail(), posterVersion: 'a1b2c3' },
      pickedBy: 1,
    }));
    expect(await screen.findByRole('heading', { name: 'The Night Kite' })).toBeVisible();
    const probe = document.querySelector('img[hidden]');
    if (!probe) throw new Error('no picture to fail');
    fireEvent.error(probe);
    // The plain look: the poster beside the words, which draws its own stand-in.
    expect(
      await screen.findByRole('img', { name: 'Poster of The Night Kite' }),
    ).toBeInTheDocument();
    expect(document.querySelector('[style*="--tile-picture"]')).toBeNull();
  });

  it('says so in the server sentence when it cannot be read', async () => {
    mount(() => refuse(500, 'Movies is not answering.'));
    expect(await screen.findByText('Movies is not answering.')).toBeVisible();
  });
});

/**
The tile alone at one size, on a page of its own.
*/
function atSize(size: TileSize) {
  const host = defineModule({
    id: 'tilehost',
    name: 'Host',
    routes: [
      {
        path: '/host',
        Component: () => (
          <Page title="Host">
            <FridayTile size={size} />
          </Page>
        ),
      },
    ],
  });
  renderModule(host, {
    at: '/host',
    beside: [moviesModule],
    who: 'parent',
    api: {
      'GET /movies/friday': () => ({
        on: '2026-12-25',
        isPicked: true,
        film: filmDetail({ title: 'A Very Long Film Title That Goes On Past Two Lines' }),
        pickedBy: 1,
      }),
    },
  });
}

describe('the Friday tile at each size', () => {
  it.each<{ size: TileSize; level: number; isPickerNamed: boolean }>([
    // One row high: the poster takes the height, the title clamps beside it,
    // and who picked it drops.
    { size: '2x1', level: 3, isPickerNamed: false },
    { size: '2x2', level: 2, isPickerNamed: true },
    { size: '1x2', level: 3, isPickerNamed: true },
    { size: '3x2', level: 2, isPickerNamed: true },
  ])('at $size', async ({ size, level, isPickerNamed }) => {
    atSize(size);
    const title = 'A Very Long Film Title That Goes On Past Two Lines';
    expect(await screen.findByRole('heading', { level, name: title })).toBeVisible();
    expect(screen.getByRole('button', { name: `Open ${title}` })).toBeVisible();
    expect(screen.getByRole('button', { name: 'Change the film' })).toBeVisible();
    expect(screen.queryByText(/picked it$/u) !== null).toBe(isPickerNamed);
  });
});

const open = async () => {
  await user.click(await screen.findByRole('button', { name: /Change the film|Pick a film/ }));
  return screen.findByRole('dialog', { name: 'Pick a film for Friday' });
};

describe('picking the film', () => {
  it('lists the shelf the server sends and sends the pick for the person here', async () => {
    const { picks } = mount(() => ({ on: '2026-12-25', isPicked: false }));
    const picker = await open();
    expect(await within(picker).findAllByRole('button', { name: /Home film/ })).toHaveLength(3);
    await user.click(within(picker).getByRole('button', { name: 'Home film 201' }));
    await waitFor(() => {
      expect(picks).toHaveLength(1);
    });
    expect(picks[0]?.filmId).toBe(201);
    expect(screen.queryByRole('dialog', { name: 'Who is it?' })).toBeNull();
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Pick a film for Friday' })).toBeNull();
    });
  });

  it('asks which of you at a bare wall before it sends', async () => {
    const { picks } = mount(() => ({ on: '2026-12-25', isPicked: false }), {}, 'wall');
    const picker = await open();
    await user.click(await within(picker).findByRole('button', { name: 'Home film 200' }));
    expect(picks).toHaveLength(0);
    const question = await screen.findByRole('dialog', { name: 'Who is it?' });
    await user.click(within(question).getByRole('button', { name: /Fi/ }));
    await waitFor(() => {
      expect(picks).toHaveLength(1);
    });
    expect(picks[0]?.filmId).toBe(200);
    expect(picks[0]?.personId).toBeGreaterThan(0);
  });

  it.each([
    'That person may not see this film. Pick another.',
    'Pick a film that is ready to watch and for the family.',
  ])('shows the refusal "%s" as the server said it', async (sentence) => {
    mount(() => ({ on: '2026-12-25', isPicked: false }), {
      'PUT /movies/friday': () => refuse(422, sentence),
    });
    const picker = await open();
    await user.click(await within(picker).findByRole('button', { name: 'Home film 200' }));
    expect(await within(picker).findByText(sentence)).toBeVisible();
    expect(screen.getByRole('dialog', { name: 'Pick a film for Friday' })).toBeVisible();
  });

  it('sends nothing more while a pick is in flight', async () => {
    const picks: FridayInput[] = [];
    const held = gate();
    mount(() => ({ on: '2026-12-25', isPicked: false }), {
      'PUT /movies/friday': async ({ body }: { body: FridayInput }) => {
        picks.push(body);
        await held.promise;
        return { on: '2026-12-25', isPicked: true, film: filmDetail({ id: body.filmId }) };
      },
    });
    const picker = await open();
    await user.click(await within(picker).findByRole('button', { name: 'Home film 200' }));
    await waitFor(() => {
      expect(picks).toHaveLength(1);
    });
    expect(within(picker).getByRole('button', { name: 'Home film 201' })).toBeDisabled();
    await user.click(within(picker).getByRole('button', { name: 'Home film 200' }));
    await user.click(within(picker).getByRole('button', { name: 'Home film 201' }));
    expect(picks).toHaveLength(1);
    held.open();
  });

  it('says so when nothing is ready', async () => {
    mount(() => ({ on: '2026-12-25', isPicked: false }), {
      'GET /movies/films': () => ({ films: [], kept: false }),
    });
    const picker = await open();
    expect(await within(picker).findByText('Nothing is ready for Friday yet')).toBeVisible();
  });

  it('shows more when a full page came back', async () => {
    mount(() => ({ on: '2026-12-25', isPicked: false }), {
      'GET /movies/films': ({ query }: { query: URLSearchParams }) => {
        const limit = Number(query.get('limit') ?? 20);
        return { films: films(Math.min(limit, 30)), kept: false };
      },
    });
    const picker = await open();
    expect(await within(picker).findAllByRole('button', { name: /Home film/ })).toHaveLength(20);
    await user.click(within(picker).getByRole('button', { name: 'Show more' }));
    await waitFor(() => {
      expect(within(picker).getAllByRole('button', { name: /Home film/ })).toHaveLength(30);
    });
    expect(within(picker).queryByRole('button', { name: 'Show more' })).toBeNull();
  });
});

describe('the Friday tile looks', () => {
  it.each([
    {
      name: 'a placement with no look saved draws as main does',
      settings: undefined,
      isFilled: true,
    },
    { name: 'the poster look fills the tile', settings: { look: 'poster' }, isFilled: true },
    {
      name: 'the plain look keeps the poster beside the words',
      settings: { look: 'plain' },
      isFilled: false,
    },
    {
      name: 'a look no longer offered falls back to the poster',
      settings: { look: 'gone' },
      isFilled: true,
    },
  ])('$name', async ({ settings, isFilled }) => {
    const host = defineModule({
      id: 'tilehost',
      name: 'Host',
      routes: [
        {
          path: '/host',
          Component: () => (
            <Page title="Host">
              {fridayWidget.render({
                id: 'tile-1',
                widget: fridayWidget.id,
                size: '2x2',
                settings,
              })}
            </Page>
          ),
        },
      ],
    });
    renderModule(host, {
      at: '/host',
      beside: [moviesModule],
      who: 'parent',
      api: {
        'GET /movies/friday': () => ({
          on: '2026-12-25',
          isPicked: true,
          film: { ...filmDetail(), posterVersion: 'a1b2c3' },
          pickedBy: 1,
        }),
      },
    });
    expect(await screen.findByRole('heading', { name: 'The Night Kite' })).toBeVisible();
    expect(document.querySelector('[style*="--tile-picture"]') !== null).toBe(isFilled);
  });
});
