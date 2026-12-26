import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import type { FilmDetail } from '@/lib/wire';
import { filmDetail } from '@/test/wireFixtures';
import { refuse } from '@/test/stubApi';
import { renderModule } from '@/test/renderModule';
import { moviesModule } from './module';
import { runtimeWords } from './filmWords';

function open(film: () => FilmDetail | Response) {
  return renderModule(moviesModule, {
    at: '/movies?sheet=movies.film&subject=101',
    api: { 'GET /movies/films/{id}': film },
  });
}

describe('the film sheet from the server', () => {
  it.each([
    ['home', 'Ready to watch at home.'],
    ['available', 'Not at home yet.'],
    ['waiting', 'Waiting for a parent.'],
    ['coming', 'On its way.'],
    ['declined', 'A parent said not this one.'],
  ] as const)('says where a %s film stands', async (state, words) => {
    open(() => filmDetail({ state }));
    expect(await screen.findByText(words)).toBeVisible();
  });

  it('says a request Seerr failed could not be got', async () => {
    open(() => filmDetail({ state: 'coming', seerrStatus: 'failed' }));
    expect(await screen.findByText('Could not get it.')).toBeVisible();
    expect(screen.getByText('Open Seerr to look at the request.')).toBeVisible();
  });

  it.each([
    ['everyone', 'For everyone'],
    ['sevenUp', '7 and up'],
    ['grownUps', 'Grown-ups'],
  ] as const)('shows age %s as %s', async (age, words) => {
    open(() => filmDetail({ age }));
    const sheet = await screen.findByRole('dialog', { name: 'The Night Kite' });
    expect(within(sheet).getByText(words)).toBeVisible();
  });

  it('shows title, year, runtime, overview and the TMDB credit', async () => {
    open(() => filmDetail());
    expect(await screen.findByText('2019')).toBeVisible();
    expect(screen.getByText('1 hr 32 min')).toBeVisible();
    expect(screen.getByText(/chase the weather/)).toBeVisible();
    expect(screen.getByText(/uses TMDB and the TMDB APIs/)).toBeVisible();
  });

  it('draws the poster from our own route', async () => {
    open(() => filmDetail());
    const image = await screen.findByRole('img', { name: 'Poster of The Night Kite' });
    expect(image).toHaveAttribute('src', '/api/v1/movies/films/101/poster?v=a1b2c3');
  });

  it('draws a block without a second title when the film has no poster', async () => {
    const unposted = filmDetail();
    delete unposted.posterVersion;
    open(() => unposted);
    await screen.findByText('Ready to watch at home.');
    expect(screen.queryByRole('img', { name: /Poster of/ })).toBeNull();
    expect(screen.getAllByText('The Night Kite')).toHaveLength(1);
    expect(screen.queryByText(/uses TMDB/)).toBeNull();
  });

  it('falls back to the block when the poster does not load', async () => {
    open(() => filmDetail());
    const image = await screen.findByRole('img', { name: 'Poster of The Night Kite' });
    image.dispatchEvent(new Event('error'));
    await screen.findByText('Ready to watch at home.');
    expect(screen.queryByRole('img', { name: /Poster of/ })).toBeNull();
  });

  it.each([
    ['a person', { askedBy: 2 }, 'Jo asked'],
    ['Seerr by name', { askedByName: 'Fi' }, 'Fi asked'],
    ['Seerr by name in lowercase', { askedByName: 'tern' }, 'Tern asked'],
  ] as const)('says who asked when it was %s', async (_, ask, words) => {
    open(() => filmDetail({ state: 'waiting', ...ask }));
    expect(await screen.findByText(words)).toBeVisible();
  });

  it('shows the server sentence when the film is not for this reader', async () => {
    open(() => refuse(404, 'That film is not here.'));
    expect(await screen.findByText('That film is not here.')).toBeVisible();
  });

  it.each([
    [92, '1 hr 32 min'],
    [120, '2 hr'],
    [45, '45 min'],
  ])('writes %i minutes as %s', (minutes, words) => {
    expect(runtimeWords(minutes)).toBe(words);
  });
});
