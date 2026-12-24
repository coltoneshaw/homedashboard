import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Film, FilmDetail } from '@/lib/wire';
import { renderModule } from '@/test/renderModule';
import { refuse } from '@/test/stubApi';
import { filmDetail } from '@/test/wireFixtures';
import { moviesModule } from './module';

const sheet = '/movies?sheet=movies.film&subject=101';
const yesName = 'Yes to The Night Kite';
const noName = 'Not this one for The Night Kite';

const waiting = (canAnswer: boolean): FilmDetail =>
  filmDetail({ state: 'waiting', seerrStatus: 'pendingApproval', askedByName: 'Fi', canAnswer });

describe('a parent answering from the film sheet', () => {
  it.each([
    { who: 'a parent', canAnswer: true, isShown: true },
    { who: 'a bare wall the server lets answer', canAnswer: true, isShown: true },
    { who: 'a kid', canAnswer: false, isShown: false },
    { who: 'a token', canAnswer: false, isShown: false },
  ])('shows the buttons for $who: $isShown', async ({ canAnswer, isShown }) => {
    renderModule(moviesModule, {
      at: sheet,
      api: { 'GET /movies/films/{id}': () => waiting(canAnswer) },
    });
    expect(await screen.findByText('Waiting for a parent.')).toBeVisible();
    expect(screen.queryByRole('button', { name: yesName }) !== null).toBe(isShown);
    expect(screen.queryByRole('button', { name: noName }) !== null).toBe(isShown);
  });

  it.each([
    {
      name: 'yes moves the film to on its way',
      press: yesName,
      answer: filmDetail({ state: 'coming', seerrStatus: 'approved', askedByName: 'Fi' }),
      words: 'On its way.',
      route: 'POST /movies/films/{id}/yes',
    },
    {
      name: 'not this one turns it down',
      press: noName,
      answer: filmDetail({ state: 'declined', seerrStatus: 'declined', askedByName: 'Fi' }),
      words: 'A parent said not this one.',
      route: 'POST /movies/films/{id}/no',
    },
    {
      name: 'an answer already given in Seerr redraws the real state',
      press: yesName,
      answer: filmDetail({ state: 'declined', seerrStatus: 'declined', askedByName: 'Fi' }),
      words: 'A parent said not this one.',
      route: 'POST /movies/films/{id}/yes',
    },
  ] as const)('$name', async ({ press, answer, words, route }) => {
    let film: FilmDetail = waiting(true);
    const posted: string[] = [];
    renderModule(moviesModule, {
      at: sheet,
      api: {
        'GET /movies/films/{id}': () => film,
        'POST /movies/films/{id}/yes': () => {
          posted.push('yes');
          film = answer;
          return film;
        },
        'POST /movies/films/{id}/no': () => {
          posted.push('no');
          film = answer;
          return film;
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: press }));
    expect(await screen.findByText(words)).toBeVisible();
    expect(posted).toEqual([route.endsWith('/yes') ? 'yes' : 'no']);
    expect(screen.queryByRole('button', { name: yesName })).toBeNull();
    expect(screen.getByText('Answered.')).toHaveFocus();
  });

  it('sends one answer when pressed twice while the first is pending', async () => {
    let calls = 0;
    let film: FilmDetail = waiting(true);
    renderModule(moviesModule, {
      at: sheet,
      api: {
        'GET /movies/films/{id}': () => film,
        'POST /movies/films/{id}/yes': async () => {
          calls += 1;
          await new Promise((resolve) => setTimeout(resolve, 300));
          film = filmDetail({ state: 'coming', seerrStatus: 'approved' });
          return film;
        },
      },
    });
    const yes = await screen.findByRole('button', { name: yesName });
    await userEvent.click(yes);
    await userEvent.click(yes);
    expect(yes).toBeDisabled();
    expect(screen.getByRole('button', { name: noName })).toBeDisabled();
    expect(await screen.findByText('On its way.')).toBeVisible();
    expect(calls).toBe(1);
  });

  it("leaves the film waiting and says nothing of its own on a 403 parent_needed: the pad is the platform's", async () => {
    renderModule(moviesModule, {
      at: sheet,
      api: {
        'GET /movies/films/{id}': () => waiting(true),
        'POST /movies/films/{id}/yes': () =>
          refuse(403, 'A parent has to do this.', { type: 'parent_needed' }),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: yesName }));
    await new Promise((resolve) => setTimeout(resolve, 300));
    expect(screen.queryByText('Could not answer')).toBeNull();
    expect(screen.getByText('Waiting for a parent.')).toBeVisible();
  });

  it.each([
    { name: 'a 409 sentence', status: 409, sentence: 'Seerr is not connected.' },
    { name: 'a 502 sentence', status: 502, sentence: 'The outside service did not answer.' },
  ])('draws $name as sent and keeps the buttons', async ({ status, sentence }) => {
    renderModule(moviesModule, {
      at: sheet,
      api: {
        'GET /movies/films/{id}': () => waiting(true),
        'POST /movies/films/{id}/yes': () => refuse(status, sentence),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: yesName }));
    expect(await screen.findByText(sentence)).toBeVisible();
    expect(screen.getByText('Waiting for a parent.')).toBeVisible();
    expect(screen.getByRole('button', { name: yesName })).toBeEnabled();
  });
});

const queued = (id: number, title: string, canAnswer: boolean): Film => {
  const { overview: _overview, ...film } = filmDetail({
    id,
    title,
    state: 'waiting',
    askedByName: 'Fi',
    canAnswer,
  });
  return film;
};

describe('answering from the waiting shelf', () => {
  it('shows the buttons on the rows the server lets this reader answer, and moves the film on yes', async () => {
    let films = [queued(301, 'Spirited Away', true), queued(302, 'Ponyo', false)];
    renderModule(moviesModule, {
      at: '/movies',
      api: {
        'GET /movies/films': ({ query }) => ({
          films: query.get('shelf') === 'waiting' ? films : [],
          kept: false,
        }),
        'POST /movies/films/{id}/yes': () => {
          films = films.filter((film) => film.id !== 301);
          return filmDetail({ id: 301, state: 'coming', seerrStatus: 'approved' });
        },
      },
    });
    const first = await screen.findByRole('button', { name: 'Yes to Spirited Away' });
    expect(screen.queryByRole('button', { name: 'Yes to Ponyo' })).toBeNull();
    await userEvent.click(first);
    expect(await screen.findByText('Ponyo')).toBeVisible();
    expect(screen.queryByText('Spirited Away')).toBeNull();
    expect(
      within(screen.getByRole('list', { name: 'Waiting for a parent' })).getAllByRole('listitem'),
    ).toHaveLength(1);
  });
});

describe('two answers in a row at a bare screen', () => {
  it('lets a second Yes go through with no refusal once the first was accepted', async () => {
    let films = [queued(301, 'Spirited Away', true), queued(302, 'Ponyo', true)];
    const posted: number[] = [];
    renderModule(moviesModule, {
      at: '/movies',
      api: {
        'GET /movies/films': ({ query }) => ({
          films: query.get('shelf') === 'waiting' ? films : [],
          kept: false,
        }),
        'POST /movies/films/{id}/yes': ({ path }) => {
          const id = Number(path['id']);
          posted.push(id);
          films = films.filter((film) => film.id !== id);
          return filmDetail({ id, state: 'coming', seerrStatus: 'approved' });
        },
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Yes to Spirited Away' }));
    await userEvent.click(await screen.findByRole('button', { name: 'Yes to Ponyo' }));
    expect(await screen.findByText('Nobody is waiting.')).toBeVisible();
    expect(posted).toEqual([301, 302]);
    expect(screen.queryByText('Could not answer')).toBeNull();
  });
});
