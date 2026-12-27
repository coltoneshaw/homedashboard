import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { ComingUpBell, SheetHost } from '@/shared/board';
import { renderUi, stubApi } from '@/test/renderUi';
import { filmDetail, notice, sounds } from '@/test/wireFixtures';
import { moviesModule } from './module';

describe('a film-ready notice', () => {
  it('opens that film when tapped in the bell', async () => {
    stubApi({
      'GET /calendar/sounds': () => sounds({}),
      'GET /calendar/events': () => ({ events: [] }),
      'GET /notices': () => ({
        notices: [
          notice({
            id: 12,
            type: 'movies.ready',
            module: 'movies',
            subject: '101',
            kind: 'event',
            level: 'attention',
            title: 'Dune is ready',
            detail: 'Ready to watch.',
            count: 1,
            createdAt: '2026-12-25T10:00:00Z',
          }),
        ],
      }),
      'GET /movies/films/{id}': () => filmDetail({ state: 'home' }),
    });
    renderUi(
      <>
        <ComingUpBell />
        <SheetHost />
      </>,
      { route: '/movies', modules: [moviesModule] },
    );
    await userEvent.click(await screen.findByRole('button', { name: /^Notifications/ }));
    await userEvent.click(await screen.findByRole('button', { name: 'Open: Dune is ready' }));
    expect(await screen.findByText('Ready to watch at home.')).toBeVisible();
  });
});
