import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { describe, expect, it } from 'vitest';
import { qk } from '@/lib/queryKeys';
import { Badge } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { moduleEntry, moduleList } from '@/test/wireFixtures';
import { Page } from './Page';

describe('Page', () => {
  it('names the page from its route, shows the trail above it, and goes back up it', async () => {
    // No server: the shell draws the sample family and the everyday theme.
    stubApi({});
    renderUi(
      <Routes>
        <Route
          path="/goals/year"
          element={<Page status={<Badge tone="family">Draft</Badge>}>The plan</Page>}
        />
        <Route path="/goals" element={<p>All the goals</p>} />
      </Routes>,
      { route: '/goals/year' },
    );
    expect(screen.getByRole('heading', { level: 1, name: 'Our year' })).toBeVisible();
    expect(screen.getByText('Draft')).toBeVisible();
    expect(screen.getByText('The plan')).toBeVisible();
    // Back and the trail wait until the server has said which pages are this reader's.
    const trail = await screen.findByRole('navigation', { name: 'You are in' });
    expect(within(trail).getByRole('button', { name: 'Goals' })).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Back' }));
    expect(await screen.findByText('All the goals')).toBeVisible();
  });

  it.each<{ at: string; closed: string[]; trail: string[] }>([
    { at: '/stock', closed: ['/meals'], trail: [] },
    { at: '/goals/reset', closed: ['/goals/:personId?'], trail: [] },
    { at: '/goals/reset', closed: [], trail: ['Goals'] },
  ])(
    'at $at with $closed closed: Back and the trail only to a page this reader may open',
    async ({ at, closed, trail }) => {
      const pages = ['/meals', '/stock', '/goals/year', '/goals/reset', '/goals/:personId?'];
      stubApi({
        'GET /modules': () =>
          moduleList({
            modules: [
              moduleEntry({
                id: 'meals',
                name: 'Meals',
                about: '',
                isEnabled: true,
                isCore: false,
                pages: pages.filter((page) => !page.startsWith('/goals') && !closed.includes(page)),
              }),
              moduleEntry({
                id: 'goals',
                name: 'Goals',
                about: '',
                isEnabled: true,
                isCore: false,
                pages: pages.filter((page) => page.startsWith('/goals') && !closed.includes(page)),
              }),
            ],
          }),
      });
      const { client } = renderUi(<Page>Body</Page>, { route: at });
      expect(await screen.findByText('Body')).toBeVisible();
      if (trail.length === 0) {
        // Once the server has answered, no trail; Back is still there, to Today.
        await waitFor(() => {
          expect(client.getQueryState(qk.modules.all())?.status).toBe('success');
        });
        expect(screen.queryByRole('navigation', { name: 'You are in' })).toBeNull();
      } else {
        const crumbs = await screen.findByRole('navigation', { name: 'You are in' });
        expect(
          within(crumbs)
            .getAllByRole('button')
            .map((each) => each.textContent),
        ).toEqual(trail);
      }
      expect(screen.getByRole('button', { name: 'Back' })).toBeVisible();
    },
  );

  it.each<{ closed: string[]; lands: string }>([
    { closed: [], lands: 'All the goals' },
    { closed: ['/goals/:personId?'], lands: 'Today' },
  ])('with $closed closed, Back goes to the parent or else to Today', async ({ closed, lands }) => {
    stubApi({
      'GET /modules': () =>
        moduleList({
          modules: [
            moduleEntry({
              id: 'goals',
              name: 'Goals',
              about: '',
              isEnabled: true,
              isCore: false,
              pages: ['/goals/year', '/goals/reset', '/goals/:personId?'].filter(
                (page) => !closed.includes(page),
              ),
            }),
          ],
        }),
    });
    // The Sunday reset, under Goals.
    const { client } = renderUi(
      <Routes>
        <Route path="/goals/reset" element={<Page>Body</Page>} />
        <Route path="/goals" element={<p>All the goals</p>} />
        <Route path="/today" element={<p>Today</p>} />
      </Routes>,
      { route: '/goals/reset' },
    );
    await waitFor(() => {
      expect(client.getQueryState(qk.modules.all())?.status).toBe('success');
    });
    await userEvent.click(screen.getByRole('button', { name: 'Back' }));
    expect(await screen.findByText(lands)).toBeVisible();
  });

  // The screen's stylesheet fits a page to its window by this mark (WallScreen.module.css).
  it.each([
    { isFitted: true, marked: true },
    { isFitted: false, marked: false },
  ])('marks its body to fit the window: isFitted $isFitted', ({ isFitted, marked }) => {
    stubApi({});
    renderUi(<Page isFitted={isFitted}>The steps</Page>, { route: '/goals/reset' });
    expect(screen.getByText('The steps').closest('[data-fits]') !== null).toBe(marked);
  });

  it('takes its own title when the page is about one thing', () => {
    stubApi({});
    renderUi(<Page title="Winnie's day">Hers</Page>, { route: '/goals/reset' });
    expect(screen.getByRole('heading', { level: 1, name: "Winnie's day" })).toBeVisible();
  });

  it('draws controls beside the title and actions at the far end', () => {
    stubApi({});
    renderUi(
      <Page title="Calendar" controls={<p>Switcher</p>} actions={<p>Nav</p>}>
        Body
      </Page>,
      { route: '/goals/reset' },
    );
    expect(screen.getByText('Switcher')).toBeVisible();
    expect(screen.getByText('Nav')).toBeVisible();
  });

  it('stacks on a phone only when the page has controls', () => {
    stubApi({});
    const withControls = renderUi(
      <Page title="Calendar" controls={<p>Switcher</p>}>
        Body
      </Page>,
      { route: '/goals/reset' },
    );
    expect(withControls.container.querySelectorAll('[class*="stacked"]')).toHaveLength(1);
    withControls.unmount();
    const plain = renderUi(<Page title="Goals">Body</Page>, { route: '/goals/reset' });
    expect(plain.container.querySelectorAll('[class*="stacked"]')).toHaveLength(0);
  });
});
