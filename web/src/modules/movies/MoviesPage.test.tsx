import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import type { Film } from '@/lib/wire';
import { fitLayout as layout } from '@/test/fitLayout';
import { renderModule } from '@/test/renderModule';
import { filmDetail } from '@/test/wireFixtures';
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

const shelf = (films: Film[]) => ({
  'GET /movies/films': () => ({ films, kept: false }),
});

type Shelves = Partial<Record<'new' | 'home' | 'waiting' | 'coming', Film[]>>;

/**
Each shelf answers its own films; one nobody filled answers none.
*/
const shelves = (answers: Shelves) => ({
  'GET /movies/films': ({ query }: { query: URLSearchParams }) => ({
    films: answers[query.get('shelf') as keyof Shelves] ?? [],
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
          queued('Spirited Away', { id: 301, state: 'waiting', askedByName: 'Fi', age: 'sevenUp' }),
        ],
        coming: [queued('Paddington', { id: 302, state: 'coming', askedByName: 'Wren' })],
      }),
    });
    expect(screen.getByRole('heading', { name: 'Movies' })).toBeVisible();
    expect(screen.getByText('Family movie night')).toBeVisible();
    expect(screen.getByRole('heading', { level: 2, name: 'Toy Story' })).toBeVisible();
    expect(screen.getByText('Ready to watch at home')).toBeVisible();
    expect(screen.getByText('New releases')).toBeVisible();
    expect(await screen.findByRole('button', { name: 'Drawn film 1' })).toBeVisible();
    expect(await screen.findByText('Fi asked · 7 and up')).toBeVisible();
    expect(await screen.findByText('Wren asked · a parent said yes')).toBeVisible();
  });

  it('changes the film for Friday from what is ready at home', async () => {
    renderModule(moviesModule, { at: '/movies' });
    await userEvent.click(screen.getByRole('button', { name: 'Change the film' }));
    const dialog = await screen.findByRole('dialog', { name: 'Pick a film for Friday' });
    expect(within(dialog).queryByRole('button', { name: /Jurassic Park/ })).toBeNull();
    await userEvent.click(within(dialog).getByRole('button', { name: /Finding Nemo/ }));
    expect(screen.getByRole('heading', { level: 2, name: 'Finding Nemo' })).toBeVisible();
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
      film: { state: 'waiting', askedByName: 'Fi', age: 'sevenUp' },
      words: 'Fi asked · 7 and up',
    },
    {
      name: 'a film a parent turned down says so in plain words',
      shelf: 'waiting',
      film: { state: 'declined', seerrStatus: 'declined', askedByName: 'Fi' },
      words: 'Fi asked · Not this one.',
    },
    {
      name: 'a film that could not be gotten says so',
      shelf: 'coming',
      film: { state: 'coming', seerrStatus: 'failed', askedByName: 'Wren' },
      words: 'Wren asked · Could not get this one.',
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

  it.each([
    { shelf: 'Ready to watch at home', kept: 2, line: '+4 more', room: 2 * 40 + 8 + 24 },
    { shelf: 'New releases', kept: 2, line: '+4 more', room: 2 * 40 + 8 + 24 },
    { shelf: 'Ready to watch at home', kept: 0, line: '6 films', room: 24 },
    { shelf: 'New releases', kept: 0, line: '6 films', room: 24 },
  ])(
    'shows $kept whole posters and "$line" on $shelf',
    async ({ shelf: name, kept, line, room }) => {
      layout(room);
      renderModule(moviesModule, { at: '/movies', api: shelf(newFilms(6)) });
      const list = await screen.findByRole('list', { name });
      expect(within(list).queryAllByRole('listitem')).toHaveLength(kept);
      expect(screen.getAllByText(line, { exact: false }).length).toBeGreaterThan(0);
    },
  );

  it('opens every film on the shelf from the line', async () => {
    layout(2 * 40 + 8 + 24);
    renderModule(moviesModule, { at: '/movies', api: shelves({ home: newFilms(6) }) });
    const list = await screen.findByRole('list', { name: 'Ready to watch at home' });
    const holder = list.parentElement;
    if (!holder) throw new Error('the shelf has no holder');
    await userEvent.click(within(holder).getByRole('button', { name: /Show all 6 films/ }));
    const sheet = await screen.findByRole('dialog', { name: 'Ready to watch at home' });
    expect(within(sheet).getAllByRole('button', { name: /Drawn film/ })).toHaveLength(6);
  });
});

describe('a poster with a long title', () => {
  it('shows the whole title on a poster in the Friday picker, where a press picks the film', async () => {
    renderModule(moviesModule, { at: '/movies' });
    await userEvent.click(screen.getByRole('button', { name: 'Change the film' }));
    const dialog = await screen.findByRole('dialog', { name: 'Pick a film for Friday' });
    const heading = within(dialog).getByRole('heading', { name: /The Incredibles/ });
    expect(heading).toHaveTextContent('The Incredibles');
    expect(heading).not.toHaveAttribute('data-whole-on-tap');
  });
});
