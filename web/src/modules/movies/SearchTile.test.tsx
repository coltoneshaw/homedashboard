import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Film } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { filmDetail } from '@/test/wireFixtures';
import { moviesModule } from './module';

const found = (count: number): Film[] =>
  Array.from({ length: count }, (_, place) => {
    const { overview: _overview, ...film } = filmDetail({
      id: 300 + place,
      title: `Found film ${String(place + 1)}`,
      state: 'available',
    });
    return film;
  });

const box = () => screen.getByRole('textbox', { name: 'Search for a film' });

function open(answer: (query: URLSearchParams) => Film[] | Response) {
  const asked = vi.fn<(query: URLSearchParams) => void>();
  renderModule(moviesModule, {
    at: '/movies',
    api: {
      'GET /movies/films': ({ query }) => {
        if (!query.has('q')) return { films: [], kept: false };
        asked(query);
        const films = answer(query);
        return films instanceof Response ? films : { films, kept: false };
      },
    },
  });
  return asked;
}

describe('the search tile', () => {
  it('asks nothing for one letter', async () => {
    const asked = open(() => found(2));
    await userEvent.type(box(), 'n');
    await new Promise((resolve) => setTimeout(resolve, 600));
    expect(asked).not.toHaveBeenCalled();
  });

  it('asks once for what was typed, after typing pauses, and shows the films', async () => {
    const asked = open(() => found(2));
    await userEvent.type(box(), 'nemo');
    expect(
      await screen.findByRole('button', { name: 'Found film 1' }, { timeout: 3000 }),
    ).toBeVisible();
    expect(asked).toHaveBeenCalledTimes(1);
    expect(asked.mock.calls[0]?.[0].get('q')).toBe('nemo');
  });

  it.each([
    {
      name: 'says so when nothing is found',
      answer: () => [] as Film[],
      words: 'Nothing found for "zz".',
    },
    {
      name: "shows the server's sentence when it refuses",
      answer: () => refuse(429, 'Too many searches. Try again in a moment.'),
      words: 'Too many searches. Try again in a moment.',
    },
  ])('$name', async ({ answer, words }) => {
    open(answer);
    await userEvent.type(box(), 'zz');
    expect(await screen.findByText(words, undefined, { timeout: 3000 })).toBeVisible();
  });

  it('keeps the results on screen while the next search loads', async () => {
    renderModule(moviesModule, {
      at: '/movies',
      api: {
        'GET /movies/films': async ({ query }) => {
          const q = query.get('q');
          if (q === null) return { films: [], kept: false };
          if (q === 'nemo') return { films: found(1), kept: false };
          await new Promise((resolve) => setTimeout(resolve, 1200));
          return { films: [], kept: false };
        },
      },
    });
    await userEvent.type(box(), 'nemo');
    await screen.findByRole('button', { name: 'Found film 1' }, { timeout: 3000 });
    await userEvent.type(box(), 's');
    await new Promise((resolve) => setTimeout(resolve, 700));
    expect(screen.getByRole('button', { name: 'Found film 1' })).toBeVisible();
    expect(
      await screen.findByText('Nothing found for "nemos".', undefined, { timeout: 4000 }),
    ).toBeVisible();
  });

  it('opens a found film as a film sheet', async () => {
    renderModule(moviesModule, {
      at: '/movies',
      api: {
        'GET /movies/films': ({ query }) =>
          query.has('q') ? { films: found(1), kept: false } : { films: [], kept: false },
        'GET /movies/films/{id}': () => filmDetail({ id: 300, title: 'Found film 1' }),
      },
    });
    await userEvent.type(box(), 'found');
    await userEvent.click(
      await screen.findByRole('button', { name: 'Found film 1' }, { timeout: 3000 }),
    );
    const sheet = await screen.findByRole('dialog', { name: 'Found film 1' });
    expect(await within(sheet).findByText('1 hr 32 min')).toBeVisible();
  });
});
