import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderUi';
import { refuse } from '@/test/stubApi';
import {
  personLog,
  personLogEntry,
  personLogLink,
  personLogSeen,
  personTodoList,
  session,
  todoList,
} from '@/test/wireFixtures';
import type { PersonLog, PersonLogSeenInput } from '@/lib/wire';
import { defineModule, defineSheet } from '@/shared/board';
import { meModule } from './module';

// The seed family is Alex 1 and Jo 2, the parents, and Fi 3 and Wren 4, the kids.
// The fixtures' now is Monday 14 December 2026, 10:05 in Chicago.
const FI = 3;
const OPEN = `/me/${String(FI)}?sheet=me.log&subject=${String(FI)}`;

const today = personLogEntry({
  id: 30,
  at: '2026-12-14T15:30:00Z',
  byId: 2,
  title: 'Jo gave you Pack the library books',
  isNew: true,
});
const earlier = personLogEntry({
  id: 29,
  at: '2026-12-14T14:00:00Z',
  title: 'You ticked Feed the dogs',
  module: 'chores',
  kind: 'done',
});
const yesterday = personLogEntry({
  id: 20,
  at: '2026-12-13T20:00:00Z',
  title: 'You bought Movie night',
  module: 'chores',
  kind: 'bought',
});
// Fi's own act, newer than the rest: the server never calls it new to her.

const own = personLogEntry({
  id: 31,
  at: '2026-12-14T15:45:00Z',
  title: 'You ticked Water the plants',
});
// Done at the bare wall: no one is named, and the server still calls it new.
const atWall = personLogEntry({
  id: 28,
  at: '2026-12-14T14:10:00Z',
  title: 'Feed the dogs was ticked',
  isNew: true,
});
// Written late: the latest time of all, though it is not the first row.
const late = personLogEntry({
  id: 27,
  at: '2026-12-14T15:50:00Z',
  title: 'Jo checked in on Plank hold',
  byId: 2,
  isNew: true,
});
const older = personLogEntry({
  id: 10,
  at: '2026-12-10T20:00:00Z',
  title: 'You checked in on Read 20 pages',
  module: 'goals',
  kind: 'checkin',
  link: personLogLink({ module: 'goals', id: '7' }),
});

const GOAL_SEEN = defineModule({
  id: 'goals',
  name: 'Goals',
  sheets: [
    defineSheet({
      id: 'goals.goal',
      Component: ({ subject }) => (subject === undefined ? null : <p>Goal sheet {subject}</p>),
    }),
  ],
});

function rowAt(rows: readonly HTMLElement[], index: number): HTMLElement {
  const row = rows[index];
  if (!row) throw new Error(`no row ${String(index)}`);
  return row;
}

interface Server {
  who?: 'parent' | 'kid' | 'wall';
  personId?: number;
  isLocked?: boolean;
  pages?: Record<string, PersonLog>;
  log?: PersonLog;
  fail?: boolean;
  seenAnswer?: () => Response;
}

function show({
  who = 'kid',
  personId,
  isLocked = false,
  pages,
  log,
  fail = false,
  seenAnswer,
}: Server) {
  const asked: string[] = [];
  const seen: PersonLogSeenInput[] = [];
  renderModule(meModule, {
    at: OPEN,
    who,
    ...(personId !== undefined && { personId }),
    beside: [GOAL_SEEN],
    api: {
      ...(isLocked && {
        'GET /session': () =>
          session({ kind: 'pin', canAdmin: false, personId: FI, role: 'kid', isLocked: true }),
      }),
      'GET /todos': () => todoList({ items: [], list: personTodoList() }),
      'GET /log': ({ query }) => {
        asked.push(query.toString());
        return fail
          ? refuse(500, 'The log is down.')
          : (pages?.[query.get('before') ?? ''] ?? log ?? personLog());
      },
      'PUT /log/seen': ({ body }) => {
        seen.push(body);
        return seenAnswer ? seenAnswer() : personLogSeen({ seenAt: body.upTo });
      },
    },
  });
  return { asked, seen };
}

const all = personLog({ entries: [today, earlier, yesterday, older] });

describe("a person's Log", () => {
  it('cuts the entries into days, newest first, the server title as sent', async () => {
    show({ log: all });
    const rows = await screen.findAllByRole('listitem');
    expect(rows.map((row) => row.textContent)).toEqual([
      '9:30 AMJo gave you Pack the library booksJ',
      '8:00 AMYou ticked Feed the dogs',
      '2:00 PMYou bought Movie night',
      '2:00 PMYou checked in on Read 20 pages',
    ]);
    expect(screen.getByRole('region', { name: 'Today' })).toBeVisible();
    expect(screen.getByRole('region', { name: 'Yesterday' })).toBeVisible();
    expect(screen.getByRole('region', { name: 'Thu, Dec 10' })).toBeVisible();
  });

  it('names who did it only when it was someone else, and marks parents-only entries', async () => {
    show({
      log: personLog({
        entries: [personLogEntry({ id: 2, title: 'Notice for parents', isParents: true }), today],
      }),
    });
    const rows = await screen.findAllByRole('listitem');
    expect(within(rowAt(rows, 0)).getByText('Parents')).toBeVisible();
    expect(within(rowAt(rows, 0)).queryByRole('img')).toBeNull();
    expect(within(rowAt(rows, 1)).queryByText('Parents')).toBeNull();
    expect(within(rowAt(rows, 1)).getByTitle('Jo')).toBeVisible();
  });

  it('opens the thing a row links to, by id', async () => {
    show({ log: all });
    await userEvent.click(await screen.findByRole('button', { name: `Open ${older.title}` }));
    expect(await screen.findByText('Goal sheet 7')).toBeVisible();
  });

  it('leaves a row with no sheet to open as plain words', async () => {
    show({ log: all });
    await screen.findByText(yesterday.title);
    expect(screen.queryByRole('button', { name: yesterday.title })).toBeNull();
  });

  it('says "Nothing yet" when there is nothing', async () => {
    show({ log: personLog({ entries: [] }) });
    expect(await screen.findByText('Nothing yet')).toBeVisible();
  });

  it("says the server's sentence when it cannot be read", async () => {
    show({ fail: true });
    expect(await screen.findByText('The log is down.')).toBeVisible();
  });

  it('pages with More, asking for what came before the last entry', async () => {
    const { asked } = show({
      log: personLog({ entries: [today, earlier], more: true }),
      pages: { '29': personLog({ entries: [older], more: false }) },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'More' }));
    expect(await screen.findByText(older.title)).toBeVisible();
    expect(screen.getAllByRole('listitem')).toHaveLength(3);
    expect(screen.queryByRole('button', { name: 'More' })).toBeNull();
    expect(asked.some((each) => each.includes('before=29'))).toBe(true);
  });
});

describe('the blue dots and marking seen', () => {
  const fresh = personLog({
    entries: [own, today, atWall, late, earlier],
    hasNew: true,
    seenAt: '2026-12-14T14:30:00Z',
  });

  it('marks what the server calls new, whoever did it, and sends seen once', async () => {
    const { seen } = show({ who: 'kid', log: fresh });
    await screen.findByText(today.title);
    const rows = screen.getAllByRole('listitem');
    // Newest first: late, own, today, atWall, earlier.
    // Fi's own act has no dot; the one done at the wall (no one named) has.
    expect(rows.map((row) => within(row).queryByRole('img', { name: 'New' }) !== null)).toEqual([
      true,
      false,
      true,
      true,
      false,
    ]);
    // Up to the latest time drawn, not the time of the first row.
    await waitFor(() => {
      expect(seen).toEqual([{ personId: FI, upTo: late.at }]);
    });
    // The write refetches the log; the marks stay for this viewing and nothing is sent again.
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(seen).toHaveLength(1);
    const marked = screen
      .getAllByRole('listitem')
      .flatMap((row) => within(row).queryAllByRole('img', { name: 'New' }));
    expect(marked).toHaveLength(3);
  });

  it.each([
    { name: 'a locked screen', refusal: () => refuse(423, 'This screen is locked.') },
    {
      name: 'a write that needs a parent',
      refusal: () => refuse(403, 'This needs a parent.', { type: 'parent_needed' }),
    },
    { name: 'a plain no', refusal: () => refuse(403, 'Only they can say they have seen it.') },
  ])('stays silent when the server refuses seen: $name', async ({ refusal }) => {
    show({ who: 'kid', log: fresh, seenAnswer: refusal });
    await screen.findByText(today.title);
    await new Promise((resolve) => setTimeout(resolve, 100));
    expect(screen.queryByText(/PIN/)).toBeNull();
    expect(screen.queryByRole('dialog', { name: /PIN|parent/i })).toBeNull();
    // The sheet is still there, dots and all.
    expect(screen.getAllByRole('img', { name: 'New' }).length).toBeGreaterThan(0);
  });

  it.each([
    { name: 'a parent reading a kid', who: 'parent', personId: 1, isLocked: false },
    { name: 'the bare wall', who: 'wall', personId: undefined, isLocked: false },
    { name: 'the kid on a locked screen', who: 'kid', personId: undefined, isLocked: true },
  ] as const)('sends nothing for $name', async ({ who, personId, isLocked }) => {
    const { seen } = show({
      who,
      isLocked,
      ...(personId !== undefined && { personId }),
      // The server sends isNew to the person alone; a reader who is not them gets none.
      log: who === 'kid' ? fresh : personLog({ entries: [{ ...today, isNew: false }, earlier] }),
    });
    await screen.findByText(today.title);
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(seen).toEqual([]);
    if (who !== 'kid') expect(screen.queryByRole('img', { name: 'New' })).toBeNull();
  });

  it('sends nothing when nothing is new', async () => {
    const { seen } = show({ who: 'kid', log: personLog({ entries: [today] }) });
    await screen.findByText(today.title);
    await new Promise((resolve) => setTimeout(resolve, 50));
    expect(seen).toEqual([]);
  });
});

describe('the To do tile', () => {
  it.each([
    { name: 'something is new', hasNew: true, dot: true },
    { name: 'nothing is new', hasNew: false, dot: false },
  ])('shows the dot on Log when $name', async ({ hasNew, dot }) => {
    renderModule(meModule, {
      at: `/me/${String(FI)}`,
      who: 'kid',
      api: {
        'GET /todos': () => todoList({ items: [], list: personTodoList() }),
        'GET /log': () => personLog({ hasNew }),
      },
    });
    const button = await screen.findByRole('button', { name: /^Log/ });
    await waitFor(() => {
      expect(within(button).queryByRole('img', { name: 'New' }) !== null).toBe(dot);
    });
  });

  it('opens the Log sheet from the Log control', async () => {
    renderModule(meModule, {
      at: `/me/${String(FI)}`,
      who: 'kid',
      api: {
        'GET /todos': () => todoList({ items: [], list: personTodoList() }),
        'GET /log': () => personLog(),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: /^Log/ }));
    expect(await screen.findByText(today.title)).toBeVisible();
  });
});
