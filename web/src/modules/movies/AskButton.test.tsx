import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { FilmDetail } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { filmDetail } from '@/test/wireFixtures';
import { moviesModule } from './module';

const sheet = '/movies?sheet=movies.film&subject=101';

describe('asking for a film from its sheet', () => {
  it.each([
    { state: 'available', isShown: true },
    { state: 'declined', isShown: true },
    { state: 'waiting', isShown: false },
    { state: 'coming', isShown: false },
    { state: 'home', isShown: false },
  ] as const)('a $state film shows Ask for this: $isShown', async ({ state, isShown }) => {
    renderModule(moviesModule, {
      at: sheet,
      api: { 'GET /movies/films/{id}': () => filmDetail({ state }) },
    });
    await screen.findByRole('img', { name: 'Poster of The Night Kite' });
    const button = screen.queryByRole('button', { name: 'Ask for The Night Kite' });
    expect(button !== null).toBe(isShown);
  });

  it.each(['available', 'declined'] as const)(
    'asks for a %s film, then says it waits for a parent and who asked',
    async (first) => {
      let film: FilmDetail = filmDetail({ state: first });
      const asked: number[] = [];
      renderModule(moviesModule, {
        at: sheet,
        api: {
          'GET /movies/films/{id}': () => film,
          'POST /movies/films/{id}/ask': ({ path }) => {
            asked.push(Number(path['id']));
            film = filmDetail({
              state: 'waiting',
              seerrStatus: 'pendingApproval',
              askedByName: 'Fi',
            });
            return film;
          },
        },
      });
      await userEvent.click(await screen.findByRole('button', { name: 'Ask for The Night Kite' }));
      expect(await screen.findByText('Waiting for a parent.')).toBeVisible();
      expect(screen.getByText('Fi asked')).toBeVisible();
      expect(screen.queryByRole('button', { name: 'Ask for The Night Kite' })).toBeNull();
      expect(asked).toEqual([101]);
      expect(screen.getByText('Asked.')).toHaveFocus();
    },
  );

  it('sends one ask when pressed twice while the first is pending, and shows it busy', async () => {
    let calls = 0;
    let film: FilmDetail = filmDetail({ state: 'available' });
    renderModule(moviesModule, {
      at: sheet,
      api: {
        'GET /movies/films/{id}': () => film,
        'POST /movies/films/{id}/ask': async () => {
          calls += 1;
          await new Promise((resolve) => setTimeout(resolve, 300));
          film = filmDetail({ state: 'waiting', askedByName: 'Fi' });
          return film;
        },
      },
    });
    const button = await screen.findByRole('button', { name: 'Ask for The Night Kite' });
    await userEvent.click(button);
    await userEvent.click(button);
    expect(button).toBeDisabled();
    expect(await screen.findByText('Waiting for a parent.')).toBeVisible();
    expect(calls).toBe(1);
  });

  it.each([
    { status: 404, sentence: 'That film is not here any more.' },
    { status: 409, sentence: 'Movies are not set up yet.' },
    { status: 409, sentence: 'Seerr is not connected.' },
    { status: 429, sentence: 'You have asked for five films this hour.' },
    { status: 502, sentence: 'Seerr would not take the ask.' },
  ])('draws the server sentence for a $status as sent', async ({ status, sentence }) => {
    renderModule(moviesModule, {
      at: sheet,
      api: {
        'GET /movies/films/{id}': () => filmDetail({ state: 'available' }),
        'POST /movies/films/{id}/ask': () => refuse(status, sentence),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Ask for The Night Kite' }));
    expect(await screen.findByText(sentence)).toBeVisible();
    expect(screen.getByRole('button', { name: 'Ask for The Night Kite' })).toBeVisible();
  });
});
