import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Route, Routes } from 'react-router';
import { beforeEach, describe, expect, it } from 'vitest';
import { resetBoards } from '@/shared/board';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderUi } from '@/test/renderUi';
import { stubApi } from '@/test/stubApi';
import { GoalsPage } from './GoalsPage';
import { resetGoals } from './goalsStore';

// No wait between steps: each click is one tick, not a timer.
const user = userEvent.setup({ delay: null });

const page = (
  <Routes>
    <Route path="/goals/:personId?" element={<GoalsPage />} />
  </Routes>
);

describe('GoalsPage', () => {
  beforeEach(() => {
    resetGoals();
    resetBoards();
    stubApi(goalsStubs());
  });

  it('keeps Our year and Sunday reset reachable from a "More" menu', async () => {
    renderUi(page, { route: '/goals' });
    await user.click(screen.getByRole('button', { name: 'More', hidden: true }));
    expect(
      await screen.findByRole('menuitem', { name: 'Our year', hidden: true }),
    ).toBeInTheDocument();
    expect(
      screen.getByRole('menuitem', { name: 'Sunday reset', hidden: true }),
    ).toBeInTheDocument();
  });
});
