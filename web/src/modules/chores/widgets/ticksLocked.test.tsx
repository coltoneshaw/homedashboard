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

function serve(options: { canTick: boolean; refusal?: string; status?: number }) {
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
        return options.refusal === undefined
          ? choreTickResult()
          : refuse(options.status ?? 403, options.refusal);
      },
    },
  });
  return sent;
}

describe("a sibling's jobs on a person tile", () => {
  it.each([
    {
      canTick: false,
      name: "Feed the cat, Wren's job",
      isLocked: true,
      sent: [] as string[],
    },
    { canTick: true, name: /^Feed the cat/, isLocked: false, sent: ['10'] },
  ])(
    'with canTick $canTick the row is locked: $isLocked, and sends $sent',
    async ({ canTick, name, isLocked, sent }) => {
      const asked = serve({ canTick });
      const row = await screen.findByRole('checkbox', { name });
      if (isLocked) expect(row).toHaveAttribute('aria-disabled', 'true');
      else expect(row).not.toHaveAttribute('aria-disabled');
      await userEvent.click(row);
      await waitFor(() => {
        expect(asked).toEqual(sent);
      });
      if (isLocked) expect(row).not.toBeChecked();
    },
  );

  it("stays pressable on a locked wall, where the server's 423 brings up the parent PIN pad", async () => {
    const sent = serve({
      canTick: true,
      status: 423,
      refusal: "This screen is locked. It needs a parent's PIN.",
    });
    const row = await screen.findByRole('checkbox', { name: /^Feed the cat/ });
    expect(row).not.toHaveAttribute('aria-disabled');
    await userEvent.click(row);
    expect(await screen.findByRole('dialog', { name: /parent's PIN/i })).toBeVisible();
    expect(sent).toEqual(['10']);
  });

  it.each([
    {
      what: 'a tick',
      status: 403,
      sentence: 'You can only tick your own jobs.',
      route: 'PUT /chores/jobs/{id}/done',
      isDone: false,
    },
    {
      what: 'an un-tick',
      status: 403,
      sentence: 'Only a parent can undo this now.',
      route: 'DELETE /chores/jobs/{id}/done',
      isDone: true,
    },
    {
      what: 'an un-tick of stars already spent',
      status: 409,
      sentence: 'Those stars are already spent.',
      route: 'DELETE /chores/jobs/{id}/done',
      isDone: true,
    },
  ] as const)(
    'when $what is refused the row stays as it was and the server sentence shows',
    async ({ status, sentence, route, isDone }) => {
      const { board, items } = choresHousehold();
      renderModule(host, {
        at: '/host',
        beside: [choresModule],
        who: 'kid',
        personId: 4,
        api: {
          ...choresStubs(),
          'GET /chores': () => ({
            ...board,
            people: board.people.map((each) =>
              each.personId === 4
                ? {
                    ...each,
                    canTick: true,
                    jobs: [
                      isDone
                        ? { ...items.feed, isDone: true, canUntick: true, tickId: 7 }
                        : items.feed,
                    ],
                  }
                : each,
            ),
          }),
          [route]: () => refuse(status, sentence),
        },
      });
      const row = await screen.findByRole('checkbox', { name: /^Feed the cat/ });
      if (isDone) expect(row).toBeChecked();
      await userEvent.click(row);
      expect(await screen.findByText(sentence)).toBeVisible();
      if (isDone) expect(row).toBeChecked();
      else expect(row).not.toBeChecked();
    },
  );
});
