import { act, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { Film, FilmList } from '@/lib/wire';
import { fitLayout as layout } from '@/test/fitLayout';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { board, filmDetail } from '@/test/wireFixtures';
import { moviesModule } from './module';

// These tests measure the typing pause and the hold after a refusal, so they
// run on fake timers: `pass` moves the clock, and nothing waits in real time.

const found = (count: number, prefix = 'Found film'): Film[] =>
  Array.from({ length: count }, (_, place) => {
    const { overview: _overview, ...film } = filmDetail({
      id: 300 + place,
      title: `${prefix} ${String(place + 1)}`,
      state: 'available',
    });
    return film;
  });

const later = (answer: FilmList, ms: number) =>
  new Promise<FilmList>((resolve) => {
    setTimeout(() => {
      resolve(answer);
    }, ms);
  });
const live = (films: Film[]): FilmList => ({
  films,
  kept: false,
  syncedAt: '2026-12-14T07:30:00Z',
});
const held = (films: Film[]): FilmList => ({ films, kept: false });

// The tile is drawn once the screen knows which widgets it may show.
const box = () => screen.findByRole('textbox', { name: 'Search for a film' });
const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
const typer = () => userEvent.setup({ delay: null });

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true });
});
afterEach(() => {
  vi.useRealTimers();
  vi.restoreAllMocks();
});

// A board with the search tile at 4x2, where its results draw inside it.
const atFull = () =>
  board({
    key: 'movies',
    isArranged: true,
    items: [{ id: 'movies.search', widget: 'movies.search', size: '4x2' }],
  });

type Answer = (q: string) => FilmList | Response | Promise<FilmList | Response>;

function open(answer: Answer, at = '/movies') {
  const asked: string[] = [];
  renderModule(moviesModule, {
    at,
    api: {
      'GET /boards/{key}': atFull,
      'GET /movies/films': ({ query }) => {
        const q = query.get('q');
        if (q === null) return { films: [], kept: false };
        asked.push(q);
        return answer(q);
      },
      'GET /movies/films/{id}': () => filmDetail({ id: 300, title: 'Found film 1' }),
    },
  });
  return asked;
}

describe('the search tile typing', () => {
  it.each([
    { name: 'one letter sends nothing', steps: [{ type: 'n' }, { wait: 800 }], asked: [] },
    {
      name: 'two letters send nothing before the pause is over',
      steps: [{ type: 'ne' }, { wait: 100 }],
      asked: [],
    },
    {
      name: 'two letters send once the pause passes',
      steps: [{ type: 'ne' }, { wait: 400 }],
      asked: ['ne'],
    },
    {
      name: 'typing again inside the pause sends only the whole text',
      steps: [{ type: 'ne' }, { wait: 100 }, { type: 'mo' }, { wait: 100 }, { wait: 500 }],
      asked: ['nemo'],
    },
    {
      name: 'a pause longer than 400 ms between words sends each',
      steps: [{ type: 'ne' }, { wait: 500 }, { type: 'mo' }, { wait: 500 }],
      asked: ['ne', 'nemo'],
    },
  ] as const)('$name', async ({ steps, asked: expected }) => {
    const asked = open(() => live(found(1)));
    const user = typer();
    for (const step of steps) {
      if ('type' in step) await user.type(await box(), step.type);
      else await pass(step.wait);
    }
    expect(asked).toEqual(expected);
  });

  it('cuts what is typed to 80 characters', async () => {
    const asked = open(() => live(found(1)));
    const user = typer();
    expect(await box()).toHaveAttribute('maxlength', '80');
    await user.click(await box());
    await user.paste('a'.repeat(90));
    await pass(400);
    expect(asked).toHaveLength(1);
    expect(asked[0]).toHaveLength(80);
  });
});

describe('the search tile answers', () => {
  it('shows the films, with a short line while it searches', async () => {
    open(() => live(found(2)));
    await typer().type(await box(), 'nemo');
    expect(screen.getByText('Searching...')).toBeVisible();
    await pass(400);
    expect(await screen.findByRole('button', { name: 'Found film 1' })).toBeVisible();
    expect(screen.queryByText('Searching...')).toBeNull();
  });

  it.each([
    { name: 'nothing found', answer: live([]), words: 'Nothing found for "zz".' },
    {
      name: 'not reachable',
      answer: held([]),
      words: 'Search cannot reach the movie service right now.',
    },
  ])('says plainly when $name', async ({ answer, words }) => {
    open(() => answer);
    await typer().type(await box(), 'zz');
    await pass(400);
    expect(await screen.findByText(words)).toBeVisible();
  });

  it('keeps the last results while the next search loads, saying it is searching', async () => {
    open((q) => (q === 'nemo' ? live(found(1)) : later(live([]), 2000)));
    const user = typer();
    await user.type(await box(), 'nemo');
    await pass(400);
    await screen.findByRole('button', { name: 'Found film 1' });
    await user.type(await box(), 's');
    await pass(400);
    expect(screen.getByRole('button', { name: 'Found film 1' })).toBeVisible();
    expect(screen.getByText('Searching...')).toBeVisible();
    await pass(2000);
    expect(await screen.findByText('Nothing found for "nemos".')).toBeVisible();
  });

  it('never lets a slow older answer replace a newer one', async () => {
    open((q) =>
      q === 'ne' ? later(live(found(1, 'Old film')), 3000) : live(found(1, 'New film')),
    );
    const user = typer();
    await user.type(await box(), 'ne');
    await pass(400);
    await user.type(await box(), 'mo');
    await pass(400);
    expect(await screen.findByRole('button', { name: 'New film 1' })).toBeVisible();
    await pass(3000);
    expect(screen.getByRole('button', { name: 'New film 1' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Old film 1' })).toBeNull();
  });

  it('shows what the server said and holds further searches after too many', async () => {
    const asked = open((q) =>
      q === 'ne'
        ? Response.json(
            {
              title: 'Too Many Requests',
              status: 429,
              detail: 'Too many searches. Try again in a moment.',
            },
            { status: 429, headers: { 'Content-Type': 'application/problem+json' } },
          )
        : live(found(1)),
    );
    const user = typer();
    await user.type(await box(), 'ne');
    await pass(400);
    expect(await screen.findByText('Too many searches. Try again in a moment.')).toBeVisible();
    await user.type(await box(), 'mo');
    await pass(9000);
    expect(asked).toEqual(['ne']);
    await pass(1500);
    expect(await screen.findByRole('button', { name: 'Found film 1' })).toBeVisible();
    expect(asked).toEqual(['ne', 'nemo']);
  });

  it('clears the box with the button, keeps focus there and drops the results at once', async () => {
    open(() => live(found(1)));
    const user = typer();
    await user.type(await box(), 'nemo');
    await pass(400);
    await screen.findByRole('button', { name: 'Found film 1' });
    await user.click(screen.getByRole('button', { name: 'Clear search' }));
    expect(await box()).toHaveValue('');
    expect(await box()).toHaveFocus();
    expect(screen.queryByRole('button', { name: 'Found film 1' })).toBeNull();
  });

  it('drops the results the moment the text falls under two letters', async () => {
    open(() => live(found(1)));
    const user = typer();
    await user.type(await box(), 'ne');
    await pass(400);
    await screen.findByRole('button', { name: 'Found film 1' });
    await user.type(await box(), '{Backspace}');
    expect(screen.queryByRole('button', { name: 'Found film 1' })).toBeNull();
  });

  it('opens a found film as a film sheet', async () => {
    open(() => live(found(1)));
    await typer().type(await box(), 'found');
    await pass(400);
    await userEvent
      .setup({ advanceTimers: vi.advanceTimersByTime })
      .click(await screen.findByRole('button', { name: 'Found film 1' }));
    const sheet = await screen.findByRole('dialog', { name: 'Found film 1' });
    expect(await within(sheet).findByText('1 hr 32 min')).toBeVisible();
  });
});

describe('a found film is a row', () => {
  it.each([
    { name: 'its year', state: 'available', line: '2024' },
    {
      name: 'its year and where it stands when asked for',
      state: 'waiting',
      line: '2024 · Waiting',
    },
  ] as const)('shows $name', async ({ state, line }) => {
    open(() => live(found(1).map((film) => ({ ...film, state, releaseDate: '2024-11-27' }))));
    await typer().type(await box(), 'found');
    await pass(400);
    const row = await screen.findByRole('button', { name: 'Found film 1' });
    expect(within(row).getByText(line)).toBeVisible();
  });
});

describe('asking from a found film', () => {
  it('asks from the row and the row then says it waits', async () => {
    let state: Film['state'] = 'available';
    renderModule(moviesModule, {
      at: '/movies',
      api: {
        'GET /boards/{key}': atFull,
        'GET /movies/films': ({ query }) =>
          query.has('q')
            ? live(found(1).map((film) => ({ ...film, state })))
            : { films: [], kept: false },
        'POST /movies/films/{id}/ask': () => {
          state = 'waiting';
          return filmDetail({ id: 300, state: 'waiting' });
        },
      },
    });
    const user = typer();
    await user.type(await box(), 'found');
    await pass(400);
    await user.click(await screen.findByRole('button', { name: 'Ask for Found film 1' }));
    await pass(100);
    const row = await screen.findByRole('button', { name: 'Found film 1' });
    expect(within(row).getByText(/Waiting/)).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Ask for Found film 1' })).toBeNull();
  });
});

describe('asking from a found film is refused', () => {
  it("draws the server's sentence under the row and keeps the button", async () => {
    renderModule(moviesModule, {
      at: '/movies',
      api: {
        'GET /boards/{key}': atFull,
        'GET /movies/films': ({ query }) =>
          query.has('q')
            ? live(found(1).map((film) => ({ ...film, state: 'available' as const })))
            : { films: [], kept: false },
        'POST /movies/films/{id}/ask': () =>
          refuse(429, 'You have asked for five films this hour.'),
      },
    });
    const user = typer();
    await user.type(await box(), 'found');
    await pass(400);
    await user.click(await screen.findByRole('button', { name: 'Ask for Found film 1' }));
    await pass(100);
    expect(await screen.findByText('You have asked for five films this hour.')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Ask for Found film 1' })).toBeVisible();
  });
});

describe('more results than the tile holds', () => {
  it('opens a sheet with every result, and a result there opens the film', async () => {
    layout(2 * 40 + 8 + 24);
    open(() => live(found(6)));
    const user = typer();
    await user.type(await box(), 'found');
    await pass(400);
    const results = await screen.findByRole('list', { name: 'Search results' });
    const more = results.parentElement;
    if (!more) throw new Error('the results have no holder');
    await user.click(within(more).getByRole('button', { name: /Show all 6 films/ }));
    const sheet = await screen.findByRole('dialog', { name: 'Search: found' });
    expect(within(sheet).getAllByRole('button', { name: /Found film/ })).toHaveLength(6);
    await user.click(within(sheet).getByRole('button', { name: 'Found film 1' }));
    expect(await screen.findByRole('dialog', { name: 'Found film 1' })).toBeVisible();
  });

  it('says so in the sheet when a search found nothing', async () => {
    open(() => live([]), '/movies?sheet=movies.shelf&subject=q:zzz');
    const sheet = await screen.findByRole('dialog', { name: 'Search: zzz' });
    expect(await within(sheet).findByText('Nothing found for "zzz".')).toBeVisible();
  });
});

// The search tile saved as a row, 2x1.
const row = (films: Film[]) =>
  renderModule(moviesModule, {
    at: '/movies',
    api: {
      'GET /boards/{key}': () =>
        board({
          key: 'movies',
          isArranged: true,
          items: [{ id: 'movies.search', widget: 'movies.search', size: '2x1' }],
        }),
      'GET /movies/films': ({ query }) =>
        query.has('q') ? live(films) : { films: [], kept: false },
    },
  });

describe('the search tile as a row (2x1)', () => {
  it.each([
    { name: 'one film', count: 1, label: 'Show 1 film' },
    { name: 'six films', count: 6, label: 'Show 6 films' },
  ])('opens $name in the shelf sheet, not in the row', async ({ count, label }) => {
    row(found(count));
    const user = typer();
    await user.type(await box(), 'found');
    await pass(400);
    await user.click(await screen.findByRole('button', { name: label }));
    const sheet = await screen.findByRole('dialog', { name: 'Search: found' });
    expect(within(sheet).getAllByRole('button', { name: /Found film/ })).toHaveLength(count);
    expect(screen.queryByRole('list', { name: 'Search results' })).not.toBeInTheDocument();
  });

  it('opens the sheet on Enter', async () => {
    row(found(2));
    const user = typer();
    await user.type(await box(), 'found{Enter}');
    expect(await screen.findByRole('dialog', { name: 'Search: found' })).toBeVisible();
  });
});

describe('a search tile stored at a size it no longer offers', () => {
  it.each([{ saved: '2x2' as const }, { saved: '3x2' as const }])(
    'still draws the box and searches when saved at $saved',
    async ({ saved }) => {
      renderModule(moviesModule, {
        at: '/movies',
        api: {
          'GET /boards/{key}': () =>
            board({
              key: 'movies',
              isArranged: true,
              items: [{ id: 'movies.search', widget: 'movies.search', size: saved }],
            }),
          'GET /movies/films': ({ query }) =>
            query.has('q') ? live(found(1)) : { films: [], kept: false },
        },
      });
      await typer().type(await box(), 'found');
      await pass(400);
      expect(await screen.findByText(/Found film 1|1 film/)).toBeVisible();
    },
  );
});
