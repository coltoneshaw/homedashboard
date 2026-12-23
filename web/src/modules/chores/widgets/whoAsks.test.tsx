import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { renderModule } from '@/test/renderUi';
import { choreItem } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { choresModule } from '../module';

// At a bare wall a tick or a take back asks one question, in one wording,
// on a person's tile and on Up for grabs alike. Fi is 3 in the seed family.
function Harness() {
  return (
    <BoardPage
      board="tilehost"
      title="Host"
      defaults={[
        { id: 'chores.person:3', widget: 'chores.person', size: '2x1', settings: { personId: 3 } },
        { id: 'chores.grabs', widget: 'chores.grabs', size: '1x1' },
      ]}
    />
  );
}
const host = defineModule({
  id: 'tilehost',
  name: 'Host',
  routes: [{ path: '/host', Component: Harness }],
});

function show() {
  const { board } = choresHousehold();
  renderModule(host, {
    at: '/host',
    beside: [choresModule],
    who: 'wall',
    api: {
      ...choresStubs(),
      'GET /chores': () => ({
        ...board,
        people: board.people.map((each) =>
          each.personId === 3
            ? {
                ...each,
                jobs: [
                  choreItem({ id: 50, title: 'Wash the dog' }),
                  choreItem({ id: 51, title: 'Sweep the porch', isDone: true }),
                ],
              }
            : each,
        ),
        grabs: [
          choreItem({ id: 60, title: 'Wipe the door' }),
          choreItem({ id: 61, title: 'Clean the shed', isDone: true, creditId: 3 }),
        ],
      }),
    },
  });
}

describe('who a tick is for, at a bare wall', () => {
  it.each([
    { tile: "Fi's tile", action: 'tick', job: 'Wash the dog' },
    { tile: "Fi's tile", action: 'take back', job: 'Sweep the porch' },
    { tile: 'Up for grabs', action: 'tick', job: 'Wipe the door' },
    { tile: 'Up for grabs', action: 'take back', job: 'Clean the shed' },
  ])('$tile, $action: asks "Who is it?"', async ({ job }) => {
    show();
    await userEvent.click(await screen.findByRole('checkbox', { name: new RegExp(job) }));
    expect(await screen.findByRole('dialog', { name: 'Who is it?' })).toBeVisible();
    expect(screen.queryByText('Who did it?')).toBeNull();
  });
});
