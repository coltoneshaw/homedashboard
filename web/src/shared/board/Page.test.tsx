import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { describe, expect, it } from 'vitest';
import { Badge } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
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
    expect(screen.getByRole('heading', { level: 2, name: 'Our year' })).toBeVisible();
    expect(screen.getByText('Draft')).toBeVisible();
    expect(screen.getByText('The plan')).toBeVisible();
    const trail = screen.getByRole('navigation', { name: 'You are in' });
    expect(within(trail).getByRole('button', { name: 'Goals' })).toBeVisible();

    await userEvent.click(screen.getByRole('button', { name: 'Back' }));
    expect(await screen.findByText('All the goals')).toBeVisible();
  });

  it('takes its own title when the page is about one thing', () => {
    stubApi({});
    renderUi(<Page title="Winnie's day">Hers</Page>, { route: '/goals/reset' });
    expect(screen.getByRole('heading', { level: 2, name: "Winnie's day" })).toBeVisible();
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
