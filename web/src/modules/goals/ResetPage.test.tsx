import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { resetGoals } from './goalsStore';
import { ResetPage } from './ResetPage';

describe('ResetPage', () => {
  beforeEach(() => {
    resetGoals();
  });

  it('looks back at the week person by person', () => {
    renderUi(<ResetPage />, { route: '/goals/reset' });
    expect(screen.getByRole('heading', { name: 'Sunday reset' })).toBeVisible();
    expect(screen.getByText('jobs done')).toBeVisible();
    expect(screen.getByRole('progressbar', { name: /^Fi: \d of \d jobs done$/ })).toBeVisible();
  });

  it('says it is sample content', () => {
    renderUi(<ResetPage />, { route: '/goals/reset' });
    expect(screen.getByText('This is sample content')).toBeVisible();
  });

  it('checks in on a shared goal from the list', async () => {
    renderUi(<ResetPage />, { route: '/goals/reset' });
    expect(screen.getByText('8 weeks since the last one')).toBeVisible();
    await userEvent.click(
      screen.getByRole('button', { name: 'We had one: Date night, once a month' }),
    );
    expect(screen.getByText('Had one this week')).toBeVisible();
    expect(screen.queryByText('Estate plan')).not.toBeInTheDocument();
  });

  it('sets up next week and starts it', async () => {
    renderUi(<ResetPage />, { route: '/goals/reset' });
    await userEvent.click(screen.getByRole('button', { name: 'Plan the rest' }));
    expect(screen.getByText('Planned')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Start the week' }));
    expect(
      screen.getByRole('heading', { name: 'The week is set. See you next Sunday.' }),
    ).toBeVisible();
  });
});
