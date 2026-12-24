import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { choresHousehold, choresStubs } from '@/test/choresHousehold';
import { refuse, renderModule } from '@/test/renderUi';
import { choreTickResult } from '@/test/wireFixtures';
import { BoardPage, defineModule } from '@/shared/board';
import { choresModule } from '../module';

// The seed family is Alex 1, Jo 2, Fi 3 and Wren 4: Wren's tile is the one a kid may not tick.
function Harness() {
  return (
    <BoardPage
      board="tilehost"
      title="Host"
      defaults={[
        { id: 'chores.person:4', widget: 'chores.person', size: '2x1', settings: { personId: 4 } },
      ]}
    />
  );
}

const host = defineModule({
  id: 'tilehost',
  name: 'Host',
  routes: [{ path: '/host', Component: Harness }],
});

function serve(options: { canTick: boolean; refusal?: string }) {
  const sent: string[] = [];
  const { board } = choresHousehold();
  renderModule(host, {
    at: '/host',
    beside: [choresModule],
    who: 'kid',
    personId: 3,
    api: {
      ...choresStubs(),
      'GET /chores': () => ({
        ...board,
        people: board.people.map((each) =>
          each.personId === 4 ? { ...each, canTick: options.canTick } : each,
        ),
      }),
      'PUT /chores/jobs/{id}/done': ({ path }) => {
        sent.push(path['id'] ?? '');
        return options.refusal === undefined ? choreTickResult() : refuse(403, options.refusal);
      },
    },
  });
  return sent;
}

describe("a sibling's jobs on a person tile", () => {
  it('are locked, named for whose they are, and cannot be ticked when the server says canTick is false', async () => {
    const sent = serve({ canTick: false });
    const row = await screen.findByRole('checkbox', { name: "Feed the cat, Wren's job" });
    expect(row).toHaveAttribute('aria-disabled', 'true');
    await userEvent.click(row);
    expect(row).not.toBeChecked();
    expect(sent).toEqual([]);
  });

  it('are ticked as before when the server says canTick is true', async () => {
    const sent = serve({ canTick: true });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the cat/ }));
    await waitFor(() => {
      expect(sent).toEqual(['10']);
    });
  });

  it("show the server's sentence when a tick is refused anyway", async () => {
    serve({ canTick: true, refusal: 'You can only tick your own jobs.' });
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the cat/ }));
    expect(await screen.findByText('You can only tick your own jobs.')).toBeVisible();
  });
});
