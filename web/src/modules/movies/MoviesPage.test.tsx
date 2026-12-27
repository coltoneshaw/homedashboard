import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Film, Friday } from '@/lib/wire';
import { posterLayout } from '@/test/fitLayout';
import { renderModule } from '@/test/renderModule';
import type { TileSize } from '@/shared/ds';
import { board, filmDetail, filmList, friday } from '@/test/wireFixtures';
import { refuse } from '@/test/stubApi';
import { moviesModule } from './module';

const newFilms = (count = 3): Film[] =>
  Array.from({ length: count }, (_, place) => {
    const { overview: _overview, ...film } = filmDetail({
      id: 200 + place,
      title: `Drawn film ${String(place + 1)}`,
      state: 'available',
    });
    return film;
  });

const pickedFriday = (): Friday =>
  friday({
    on: '2026-12-25',
    isPicked: true,
    film: filmDetail(),
    pickedBy: 1,
  });

const shelf = (films: Film[]) => ({
  'GET /movies/friday': () => pickedFriday(),
  'GET /movies/films': () => filmList({ films }),
});

type Shelves = Partial<Record<'new' | 'home' | 'waiting' | 'coming' | 'failed', Film[]>>;

/**
Each shelf answers its own films; one nobody filled answers none. The coming
shelf answers what Seerr could not get apart, in failed.
*/
const shelves = (answers: Shelves) => ({
  'GET /movies/friday': () => pickedFriday(),
  'GET /movies/films': ({ query }: { query: URLSearchParams }) => ({
    films: answers[query.get('shelf') as keyof Shelves] ?? [],
    ...(query.get('shelf') === 'coming' && answers.failed && { failed: answers.failed }),
    kept: false,
  }),
});

const queued = (title: string, overrides: Partial<Film>): Film => {
  const { overview: _overview, ...film } = filmDetail({ title, ...overrides });
  return film;
};

describe('MoviesPage', () => {
  it('shows the Friday film, both shelves and the queue', async () => {
    renderModule(moviesModule, {
      at: '/movies',
      api: shelves({
        new: newFilms(),
        waiting: [
          queued('Spirited Away', { id: 301, state: 'waiting', askedBy: 3, age: 'sevenUp' }),
        ],
        coming: [queued('Paddington', { id: 302, state: 'coming', askedBy: 4 })],
      }),
    });
    expect(screen.getByRole('heading', { name: 'Movies' })).toBeVisible();
    expect(await screen.findByText('Family movie night')).toBeVisible();
    expect(await screen.findByRole('heading', { name: 'The Night Kite' })).toBeVisible();
    expect(screen.getByText('Ready to watch at home')).toBeVisible();
    expect(screen.getByText('New releases')).toBeVisible();
    expect(await screen.findByRole('button', { name: 'Drawn film 1' })).toBeVisible();
    expect(await screen.findByText('Fi asked · 7 and up')).toBeVisible();
    expect(await screen.findByText('Wren asked · a parent said yes')).toBeVisible();
  });

  it('opens a new release as a film from the server', async () => {
    renderModule(moviesModule, {
      at: '/movies',
      api: {
        ...shelf(newFilms()),
        'GET /movies/films/{id}': () => filmDetail({ id: 200, title: 'Drawn film 1' }),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Drawn film 1' }));
    const sheet = await screen.findByRole('dialog', { name: 'Drawn film 1' });
    expect(await within(sheet).findByText('1 hr 32 min')).toBeVisible();
  });

  it('opens the whole shelf from the New releases heading', async () => {
    renderModule(moviesModule, { at: '/movies', api: shelf(newFilms()) });
    await screen.findByRole('button', { name: 'Drawn film 1' });
    await userEvent.click(screen.getByRole('button', { name: 'Open New releases full screen' }));
    const sheet = await screen.findByRole('dialog', { name: 'New releases' });
    expect(within(sheet).getAllByRole('button', { name: /Drawn film/ })).toHaveLength(3);
    expect(within(sheet).getAllByText('For everyone')).toHaveLength(3);
  });

  it('says so plainly in the shelf sheet when nothing is new', async () => {
    renderModule(moviesModule, { at: '/movies?sheet=movies.shelf&subject=new', api: shelf([]) });
    const sheet = await screen.findByRole('dialog', { name: 'New releases' });
    expect(await within(sheet).findByText('Nothing new yet.')).toBeVisible();
  });

  it('says so plainly when nothing is new', async () => {
    renderModule(moviesModule, { at: '/movies', api: shelf([]) });
    expect(await screen.findByText('Nothing new yet.')).toBeVisible();
  });

  it('shows the server sentence when the shelf cannot be read', async () => {
    renderModule(moviesModule, {
      at: '/movies',
      api: { 'GET /movies/films': () => refuse(500, 'Movies is not answering.') },
    });
    expect(await screen.findByText('Movies is not answering.')).toBeVisible();
  });

  it.each([
    {
      name: 'a waiting film says who asked and its age',
      shelf: 'waiting',
      film: { state: 'waiting', askedBy: 3, age: 'sevenUp' },
      words: 'Fi asked · 7 and up',
    },
    {
      name: 'a film a parent turned down says so in plain words',
      shelf: 'waiting',
      film: { state: 'declined', seerrStatus: 'declined', askedBy: 3 },
      words: 'Fi asked · a parent said no',
    },
    {
      name: 'a film that could not be gotten is named under the list, not on its way',
      shelf: 'failed',
      film: { state: 'coming', seerrStatus: 'failed', askedBy: 4 },
      words: 'Could not get: Spirited Away',
    },
    {
      name: 'a film nobody is named for still has its line',
      shelf: 'coming',
      film: { state: 'coming' },
      words: 'A parent said yes',
    },
  ] as const)('$name', async ({ shelf: which, film, words }) => {
    renderModule(moviesModule, {
      at: '/movies',
      api: shelves({ [which]: [queued('Spirited Away', { id: 301, ...film })] }),
    });
    expect(await screen.findByText(words)).toBeVisible();
  });

  it('names what Seerr could not get, as the server sends it apart, under On its way', async () => {
    renderModule(moviesModule, {
      at: '/movies',
      api: shelves({
        coming: [queued('Paddington 2', { id: 302, state: 'coming', askedBy: 4 })],
        failed: [queued('Spirited Away', { id: 301, state: 'coming', seerrStatus: 'failed' })],
      }),
    });
    expect(await screen.findByRole('button', { name: 'Paddington 2' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Spirited Away' })).toBeNull();
    expect(screen.getByText('Could not get: Spirited Away')).toBeVisible();
  });

  it.each([
    { empty: 'Nobody is waiting.' },
    { empty: 'Nothing on its way.' },
    { empty: 'Nothing is ready yet.' },
  ])('says "$empty" when its shelf is empty', async ({ empty }) => {
    renderModule(moviesModule, { at: '/movies', api: shelves({}) });
    expect(await screen.findByText(empty)).toBeVisible();
  });

  it('opens a queued film as its sheet', async () => {
    renderModule(moviesModule, {
      at: '/movies',
      api: {
        ...shelves({ waiting: [queued('Spirited Away', { id: 301, state: 'waiting' })] }),
        'GET /movies/films/{id}': () =>
          filmDetail({ id: 301, title: 'Spirited Away', state: 'waiting' }),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Spirited Away' }));
    expect(await screen.findByRole('dialog', { name: 'Spirited Away' })).toBeVisible();
  });
});

describe('the shelves in a short tile', () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  // A one-row tile shows a strip of whole posters and "+N more" as its last
  // cell, a taller one every poster; a tile too short for one poster, the count.
  it.each([
    { shelf: 'Ready to watch at home', height: 300, kept: 6, line: null },
    { shelf: 'New releases', height: 300, kept: 6, line: null },
    { shelf: 'Ready to watch at home', height: 500, kept: 6, line: null },
    { shelf: 'New releases', height: 500, kept: 6, line: null },
    { shelf: 'Ready to watch at home', height: 24, kept: 0, line: '6 films' },
    { shelf: 'New releases', height: 24, kept: 0, line: '6 films' },
  ])(
    'shows $kept whole posters and "$line" on $shelf',
    async ({ shelf: name, height, kept, line }) => {
      posterLayout(600, height);
      renderModule(moviesModule, { at: '/movies', api: shelf(newFilms(6)) });
      const list = await screen.findByRole('list', { name });
      const posters = within(list)
        .queryAllByRole('listitem')
        .filter((item) => item.dataset['posterCard'] !== undefined);
      expect(posters).toHaveLength(kept);
      if (line) expect(within(list).getByText(line, { exact: false })).toBeVisible();
    },
  );

  it('says "1 film" for one film too many for the room', async () => {
    posterLayout(600, 24);
    renderModule(moviesModule, { at: '/movies', api: shelf(newFilms(1)) });
    const list = await screen.findByRole('list', { name: 'New releases' });
    expect(within(list).getByText('1 film')).toBeVisible();
  });

  it('opens every film on the shelf from the line', async () => {
    posterLayout(600, 300);
    renderModule(moviesModule, { at: '/movies', api: shelves({ home: newFilms(30) }) });
    const list = await screen.findByRole('list', { name: 'Ready to watch at home' });
    const holder = list.parentElement;
    if (!holder) throw new Error('the shelf has no holder');
    await userEvent.click(within(holder).getByRole('button', { name: /Show all 30 films/ }));
    const sheet = await screen.findByRole('dialog', { name: 'Ready to watch at home' });
    expect(within(sheet).getAllByRole('button', { name: /Drawn film/ })).toHaveLength(30);
  });
});

// The Movies board saved with these tiles.
const boardOf = (items: { id: string; widget: string; size: TileSize }[]) =>
  renderModule(moviesModule, {
    at: '/movies',
    api: {
      ...shelves({ new: [queued('Paddington 2', { id: 302, state: 'available' })] }),
      'GET /boards/{key}': () => board({ key: 'movies', isArranged: true, items }),
      'GET /movies/films/{id}': () => filmDetail({ id: 302, title: 'Paddington 2' }),
    },
  });

describe('the Movies board as it starts', () => {
  it.each([
    { size: '3x2' as const, hasBox: true },
    { size: '4x2' as const, hasBox: true },
    { size: '2x2' as const, hasBox: false },
  ])('New releases at $size has a search box in its head: $hasBox', async ({ size, hasBox }) => {
    boardOf([{ id: 'movies.new', widget: 'movies.new', size }]);
    expect(await screen.findByText('Paddington 2')).toBeVisible();
    expect(screen.queryByRole('textbox', { name: 'Search for a film' }) !== null).toBe(hasBox);
    expect(screen.queryByText('Tap a film') !== null).toBe(!hasBox);
  });

  it('opens what the head search finds in the shelf sheet', async () => {
    boardOf([{ id: 'movies.new', widget: 'movies.new', size: '3x2' }]);
    const user = userEvent.setup();
    await user.type(
      await screen.findByRole('textbox', { name: 'Search for a film' }),
      'paddington{Enter}',
    );
    expect(await screen.findByRole('dialog', { name: 'Search: paddington' })).toBeVisible();
  });

  it.each([
    { size: '1x2' as const, head: 'Friday' },
    { size: '2x2' as const, head: 'This Friday' },
  ])('Friday at $size says $head in its head', async ({ size, head }) => {
    boardOf([{ id: 'movies.friday', widget: 'movies.friday', size }]);
    expect(await screen.findByText(head)).toBeVisible();
  });
});
