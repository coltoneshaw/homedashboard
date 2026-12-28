import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { BoardPage, defineModule } from '@/shared/board';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { fitLayout as layout } from '@/test/fitLayout';
import { renderModule } from '@/test/renderModule';
import { choresModule } from '../module';

// Person 2's jobs tile on their own board (Jo in the test family), with room for one row and the "+N more" line.
function Page() {
  return (
    <BoardPage
      board="cards"
      title="Cards"
      personId={2}
      defaults={[{ id: 'chores.mine', widget: 'chores.mine', size: '1x1', settings: {} }]}
    />
  );
}

const host = defineModule({
  id: 'cards',
  name: 'Cards',
  routes: [{ path: '/cards', Component: Page }],
});

async function openAll() {
  layout(40 + 8 + 24);
  await userEvent.click(await screen.findByRole('button', { name: /^Show all \d+ jobs/ }));

  return screen.findByRole('dialog', { name: /Jo's jobs/ });
}

describe("a person's jobs pop-out", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('"+N more" on the jobs tile opens every one of their jobs', async () => {
    renderModule(choresModule, { at: '/cards', beside: [host], api: choresStubs() });
    const dialog = await openAll();
    for (const title of ['Feed the cat', 'Take out the bins', 'Water the plants'])
      expect(within(dialog).getByText(title)).toBeVisible();
  });

  it('folds what was done before it opened under "Done today"', async () => {
    const { board, items } = choresHousehold();
    const done = { ...items.feed, isDone: true, doneOn: '2026-12-14' };
    const owner = board.people.find((one) => one.personId === 2);
    if (!owner) throw new TypeError('no person 2');
    const people = board.people.map((one) =>
      one === owner
        ? { ...owner, jobs: owner.jobs.map((job) => (job.id === done.id ? done : job)) }
        : one,
    );
    renderModule(choresModule, {
      at: '/cards',
      beside: [host],
      api: { ...choresStubs(), 'GET /chores': () => ({ ...board, people }) },
    });
    const dialog = await openAll();
    expect(within(dialog).queryByText('Feed the cat')).toBeNull();
    await userEvent.click(within(dialog).getByRole('button', { name: 'Done today (1)' }));
    expect(within(dialog).getByText('Feed the cat')).toBeVisible();
  });
});
