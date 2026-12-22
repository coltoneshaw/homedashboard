import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it } from 'vitest';
import { choresStubs } from '@/test/choresHousehold';
import { renderUi, stubApi } from '@/test/renderUi';
import { resetGoals } from './goalsStore';
import { ResetPage } from './ResetPage';

describe('ResetPage', () => {
  beforeEach(() => {
    resetGoals();
  });

  it('looks back at the week from the chores board', async () => {
    stubApi(choresStubs());
    renderUi(<ResetPage />, { route: '/goals/reset' });
    expect(screen.getByRole('heading', { name: 'Sunday reset' })).toBeVisible();
    expect(await screen.findByText('done so far')).toBeVisible();
    expect(screen.getByText('7 of 9')).toBeVisible();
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
