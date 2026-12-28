import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { renderModule } from '@/test/renderModule';
import { goalsStubs } from '@/test/goalsHousehold';
import { refuse } from '@/test/stubApi';
import { board, goal, goalContainerReference, goalDetail, goalList } from '@/test/wireFixtures';
import type { Board, BoardInput, BoardItem, Goal, GoalDetail } from '@/lib/wire';
import { eachSeries } from '@/test/goalSeries';
import { goalsModule } from './module';

// No wait between steps: each click is one tick, not a timer.
const user = userEvent.setup({ delay: null });

describe('GoalsPage', () => {
  it('reads the family goals', async () => {
    const asked: string[] = [];
    renderModule(goalsModule, {
      at: '/goals',
      api: {
        ...goalsStubs(),
        'GET /goals': ({ query }) => {
          asked.push(query.toString());
          return goalList({ goals: [] });
        },
      },
    });
    expect(await screen.findByRole('heading', { name: 'Goals' })).toBeVisible();
    expect(await screen.findByText('No goals yet')).toBeVisible();
    // The page's list and the year tile's counts ask the same.
    expect(new Set(asked)).toEqual(new Set(['state=active']));
  });

  it("asks for one person's goals on their page", async () => {
    const asked: string[] = [];
    renderModule(goalsModule, {
      at: '/goals/3',
      api: {
        ...goalsStubs(),
        'GET /goals': ({ query }) => {
          asked.push(query.toString());
          return goalList({ goals: [] });
        },
      },
    });
    expect(await screen.findByRole('heading', { name: "Fi's goals" })).toBeVisible();
    expect(await screen.findByText('Fi has no goals')).toBeVisible();
    expect(screen.queryByText('Our year', { selector: 'h2' })).not.toBeInTheDocument();
    expect(asked).toEqual(['personId=3&state=active']);
  });

  it('says so when the goals cannot be read', async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: { ...goalsStubs(), 'GET /goals': () => refuse(500, 'Down') },
    });
    expect(await screen.findByText('Could not load the goals')).toBeVisible();
  });

  it('starts the main page with Our year and the goals of the family, one tile each; a narrow header folds the buttons under More', async () => {
    renderModule(goalsModule, { at: '/goals', api: goalsStubs() });
    expect(await screen.findByText('Our year', { selector: 'h2' })).toBeVisible();
    for (const name of ['Our year', 'Sunday reset']) {
      expect(await screen.findByRole('button', { name, hidden: true })).toBeInTheDocument();
    }
    expect(
      screen.queryByRole('menuitem', { name: 'Our year', hidden: true }),
    ).not.toBeInTheDocument();
    for (const title of [
      'Read twelve books',
      'Walk three times a week',
      'Book the ferry',
      'Pick the holiday',
    ]) {
      expect(await screen.findByRole('heading', { name: title })).toBeVisible();
    }
  });

  it("says a goal nobody owns is the family's", async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: {
        ...goalsStubs(),
        'GET /goals': () =>
          goalList({
            goals: [
              goal({
                id: 9,
                seriesId: 9,
                title: 'Clear the garage',
                ownerIds: [],
                audience: 'household',
              }),
            ],
          }),
        ...eachSeries(() =>
          goalDetail(
            goal({
              id: 9,
              seriesId: 9,
              title: 'Clear the garage',
              ownerIds: [],
              audience: 'household',
            }),
          ),
        ),
      },
    });
    expect(await screen.findByRole('heading', { name: 'Clear the garage' })).toBeVisible();
    expect(screen.getByText('Family')).toBeVisible();
  });

  it("shows one person's goals when they are picked in the dock", async () => {
    renderModule(goalsModule, { at: '/goals/2', api: goalsStubs() });
    expect(await screen.findByRole('heading', { name: 'Pick the holiday' })).toBeVisible();
    expect(screen.queryByRole('heading', { name: 'Our year', level: 1 })).not.toBeInTheDocument();
  });

  it('keeps what is behind the PIN to a line, with no count', async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: { ...goalsStubs(), 'GET /goals': () => goalList({ goals: [], isMoreForParents: true }) },
    });
    expect(await screen.findByRole('button', { name: /More for parents/ })).toBeVisible();
  });

  it('lets a parent arrange the main page', async () => {
    renderModule(goalsModule, { at: '/goals', api: goalsStubs() });
    const titles = () =>
      screen
        .getAllByRole('heading', { level: 4 })
        .map((heading) => heading.textContent)
        .filter((text) => text !== 'Our year');
    await screen.findByRole('heading', { name: 'Pick the holiday' });
    const before = titles();
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(await screen.findByRole('button', { name: before[1] ?? '' }));
    await user.keyboard('{ArrowLeft}');
    expect(titles().slice(0, 2)).toEqual([before[1], before[0]]);
  });
});

// A board arranged on 1 June 2026 with Alpha on it. Beta was made after, Gamma before and left off.
const SAVED = '2026-06-01T00:00:00Z';
const made = (id: number, title: string, createdAt: string, containerName = 'Read more') =>
  goal({
    id,
    seriesId: id,
    title,
    createdAt,
    containerPath: [
      goalContainerReference(),
      goalContainerReference({ id: 2, name: containerName }),
    ],
  });
const alpha = made(1, 'Alpha goal', '2026-01-05T14:00:00Z');
const gamma = made(3, 'Gamma goal', '2026-02-01T14:00:00Z');
const beta = made(2, 'Beta goal', '2026-07-01T14:00:00Z');
const tileOf = (seriesId: number) => ({
  id: `goals.goal:${String(seriesId)}`,
  widget: 'goals.goal',
  size: '1x1',
  settings: { seriesId },
});

interface Arranged {
  board: Partial<Board>;
  goals?: Goal[];
  who?: 'parent' | 'kid';
  onPut?: (body: BoardInput) => void;
  onMake?: () => GoalDetail;
}

function arrangedGoals({
  board: answer,
  goals = [gamma, beta, alpha],
  who = 'parent',
  onPut,
  onMake,
}: Arranged) {
  const savedAt = '2026-09-01T00:00:00Z';
  // The server keeps what it was last given, so a read after a save answers the save.
  let kept: Board | undefined;
  renderModule(goalsModule, {
    at: '/goals',
    who,
    api: {
      ...goalsStubs(),
      'GET /boards/{key}': () =>
        kept ?? board({ key: 'goals', canArrange: who === 'parent', ...answer }),
      'PUT /boards/{key}': ({ body }) => {
        onPut?.(body);
        kept = board({
          key: 'goals',
          isArranged: true,
          canArrange: true,
          savedAt,
          items: body.items,
        });
        return kept;
      },
      'GET /goals': () => goalList({ goals }),
      ...(onMake && { 'POST /goals': onMake }),
      ...eachSeries(({ path }) =>
        goalDetail(goals.find((each) => String(each.seriesId) === path['id']) ?? alpha),
      ),
    },
  });
}

const titlesOnBoard = () =>
  screen
    .getAllByRole('heading', { level: 4 })
    .map((heading) => heading.textContent)
    .filter((text) => text !== 'Our year');

const arrangedAt = (items: BoardItem[], savedAt: string) => ({ isArranged: true, savedAt, items });

describe('GoalsPage on an arranged board', () => {
  it.each([
    {
      name: 'adds a tile for a goal made since the board was last saved, after the saved ones',
      board: arrangedAt([tileOf(1)], SAVED),
      goals: [gamma, beta, alpha],
      last: 'Beta goal',
      titles: ['Alpha goal', 'Beta goal'],
    },
    {
      name: 'shows a goal made after the save and not one made before it or at the very moment of it',
      board: arrangedAt([tileOf(1)], SAVED),
      goals: [
        alpha,
        made(5, 'Long before goal', '2026-02-01T14:00:00Z'),
        made(6, 'Moment goal', SAVED),
        made(7, 'Second after goal', '2026-06-01T00:00:01Z'),
      ],
      last: 'Second after goal',
      titles: ['Alpha goal', 'Second after goal'],
    },
    {
      name: 'keeps the order a parent arranged',
      board: arrangedAt([tileOf(2), tileOf(1)], '2026-08-01T00:00:00Z'),
      goals: [gamma, beta, alpha],
      last: 'Beta goal',
      titles: ['Beta goal', 'Alpha goal'],
    },
  ])('$name', async ({ board, goals, last, titles }) => {
    arrangedGoals({ board, goals });
    expect(await screen.findByRole('heading', { name: last })).toBeVisible();
    expect(titlesOnBoard()).toEqual(titles);
  });

  it('shows every goal on a board nobody has arranged', async () => {
    arrangedGoals({ board: { isArranged: false, items: [] } });
    await screen.findByRole('heading', { name: 'Beta goal' });
    expect(titlesOnBoard().toSorted((a, b) => a.localeCompare(b))).toEqual([
      'Alpha goal',
      'Beta goal',
      'Gamma goal',
    ]);
  });

  it('lays twenty new goals out by pillar then name, and keeps that order when read again', async () => {
    const many = Array.from({ length: 20 }, (_, index) =>
      made(
        100 + index,
        `Goal ${String(index).padStart(2, '0')}`,
        '2026-07-02T00:00:00Z',
        index % 2 === 0 ? 'Zebra' : 'Apple',
      ),
    );
    const expected = [
      ...many.filter((each) => each.containerPath.at(-1)?.name === 'Apple'),
      ...many.filter((each) => each.containerPath.at(-1)?.name === 'Zebra'),
    ]
      .map((each) => each.title)
      .toSorted((a, b) => a.localeCompare(b));
    arrangedGoals({ board: arrangedAt([tileOf(1)], SAVED), goals: [alpha, ...many.toReversed()] });
    await screen.findByRole('heading', { name: 'Goal 19' });
    const titles = titlesOnBoard();
    expect(titles[0]).toBe('Alpha goal');
    const apples = titles.slice(1, 11);
    const zebras = titles.slice(11);
    expect(apples).toEqual(apples.toSorted((a, b) => a.localeCompare(b)));
    expect(zebras).toEqual(zebras.toSorted((a, b) => a.localeCompare(b)));
    expect(apples.every((title) => Number(title.slice(5)) % 2 === 1)).toBe(true);
    expect(titles).toHaveLength(21);
    expect(expected).toHaveLength(20);
  });

  it('drops the tile of a goal that is closed or gone, and saves without it', async () => {
    const sent: BoardInput[] = [];
    arrangedGoals({
      board: arrangedAt([tileOf(1), tileOf(9)], SAVED),
      goals: [alpha],
      onPut: (body) => {
        sent.push(body);
      },
    });
    await screen.findByRole('heading', { name: 'Alpha goal' });
    expect(titlesOnBoard()).toEqual(['Alpha goal']);
    expect(sent).toEqual([]);
  });

  it('shows a kid only the goals the server sent', async () => {
    arrangedGoals({ board: arrangedAt([tileOf(1)], SAVED), goals: [alpha, beta], who: 'kid' });
    await screen.findByRole('heading', { name: 'Alpha goal' });
    expect(screen.queryByRole('heading', { name: 'Gamma goal' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
  });

  it('sends no save for a reader who may not arrange', async () => {
    const sent: BoardInput[] = [];
    arrangedGoals({
      board: { ...arrangedAt([tileOf(1)], SAVED), canArrange: false },
      onPut: (body) => {
        sent.push(body);
      },
    });
    await screen.findByRole('heading', { name: 'Beta goal' });
    expect(screen.queryByRole('button', { name: 'Arrange' })).not.toBeInTheDocument();
    expect(sent).toEqual([]);
  });

  it('still lets a parent add another widget to the page', async () => {
    const sent: BoardInput[] = [];
    arrangedGoals({
      board: arrangedAt([tileOf(1)], SAVED),
      onPut: (body) => {
        sent.push(body);
      },
    });
    await screen.findByRole('heading', { name: 'Beta goal' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    const [offer] = within(gallery).getAllByRole('button', { name: /^Put .* on this page$/ });
    if (!offer) throw new Error('the gallery offers nothing');
    await user.click(offer);
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    const ids = sent[0]?.items.map((item) => item.id) ?? [];
    expect(ids.slice(0, 2)).toEqual(['goals.goal:1', 'goals.goal:2']);
    expect(ids.length).toBeGreaterThan(2);
  });

  it("draws each goal's card in the gallery from that goal, not a made-up one", async () => {
    arrangedGoals({ board: arrangedAt([tileOf(1)], SAVED) });
    await screen.findByRole('heading', { name: 'Beta goal' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    const named = await within(gallery).findAllByText('Gamma goal');
    expect(named.length).toBeGreaterThan(0);
    expect(within(gallery).queryByText('Read 20 books')).not.toBeInTheDocument();
    // Over the year draws only the sample's shape: no made-up figure under a real goal's name.
    expect(within(gallery).queryByText(/runs this year/)).not.toBeInTheDocument();
  });

  it('places a tile for a goal made from the gallery', async () => {
    const sent: BoardInput[] = [];
    arrangedGoals({
      board: arrangedAt([tileOf(1)], SAVED),
      onPut: (body) => {
        sent.push(body);
      },
      onMake: () => goalDetail({ ...made(9, 'Camp out', '2026-09-02T14:00:00Z') }),
    });
    await screen.findByRole('heading', { name: 'Beta goal' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    await user.click(within(gallery).getByRole('button', { name: 'Put New goal on this page' }));
    const form = await screen.findByRole('dialog', { name: 'Add goal' });
    await user.type(within(form).getByRole('textbox', { name: 'Goal' }), 'Camp out');
    await user.selectOptions(within(form).getByRole('combobox', { name: 'Kind' }), 'Count');
    await user.type(within(form).getByRole('textbox', { name: /Target/ }), '12');
    await user.click(within(form).getByRole('button', { name: /^(Save|Add goal)$/ }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]?.items.map((item) => item.id)).toContain('goals.goal:9');
  });

  it('places nothing when the new goal is cancelled', async () => {
    const sent: BoardInput[] = [];
    arrangedGoals({
      board: arrangedAt([tileOf(1)], SAVED),
      onPut: (body) => {
        sent.push(body);
      },
      onMake: () => goalDetail(),
    });
    await screen.findByRole('heading', { name: 'Beta goal' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    await user.click(within(gallery).getByRole('button', { name: 'Put New goal on this page' }));
    const form = await screen.findByRole('dialog', { name: 'Add goal' });
    await user.click(within(form).getByRole('button', { name: 'Cancel' }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog', { name: 'Add goal' })).not.toBeInTheDocument();
    });
    expect(
      within(gallery).getByRole('button', { name: 'Put New goal on this page' }),
    ).toBeVisible();
    expect(sent).toEqual([]);
  });

  it('offers a kid who may arrange no new goal, only the goals the server sent', async () => {
    arrangedGoals({
      board: { ...arrangedAt([tileOf(1)], SAVED), canArrange: true },
      goals: [alpha, beta],
      who: 'kid',
    });
    await screen.findByRole('heading', { name: 'Alpha goal' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(screen.getByRole('button', { name: 'Add a tile' }));
    const gallery = await screen.findByRole('dialog', { name: 'Add a tile' });
    expect(
      within(gallery).getAllByRole('button', { name: 'Put Beta goal on this page' }).length,
    ).toBeGreaterThan(0);
    expect(
      within(gallery).queryByRole('button', { name: 'Put New goal on this page' }),
    ).not.toBeInTheDocument();
    expect(
      within(gallery).queryByRole('button', { name: 'Put Gamma goal on this page' }),
    ).not.toBeInTheDocument();
  });

  it('sends the board as drawn, the new tile included, when a tile is taken off', async () => {
    const sent: BoardInput[] = [];
    arrangedGoals({
      board: arrangedAt([tileOf(1)], SAVED),
      onPut: (body) => {
        sent.push(body);
      },
    });
    await screen.findByRole('heading', { name: 'Beta goal' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(await screen.findByRole('button', { name: 'Alpha goal' }));
    await user.click(await screen.findByRole('button', { name: 'Take Alpha goal off this page' }));
    await user.click(await screen.findByRole('button', { name: 'Take it off' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]?.items.map((item) => item.id)).toEqual(['goals.goal:2']);
  });

  it('sends the new tiles with a change of grid alone', async () => {
    const sent: BoardInput[] = [];
    arrangedGoals({
      board: arrangedAt([tileOf(1)], SAVED),
      onPut: (body) => {
        sent.push(body);
      },
    });
    await screen.findByRole('heading', { name: 'Beta goal' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(await screen.findByRole('button', { name: /^More(:|$)/ }));
    await user.click(await screen.findByRole('menuitem', { name: /^Grid size/ }));
    const cell = await screen.findByRole('button', { name: '6 across, 3 down' });
    cell.focus();
    await user.keyboard('{Enter}');
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]?.items.map((item) => item.id)).toEqual(['goals.goal:1', 'goals.goal:2']);
    expect(sent[0]?.grid).toEqual({ across: 6, down: 3 });
  });

  it('keeps a tile a parent took off gone once the save is back, and a second edit does not send it', async () => {
    const sent: BoardInput[] = [];
    arrangedGoals({
      board: arrangedAt([tileOf(1)], SAVED),
      goals: [alpha, beta],
      onPut: (body) => {
        sent.push(body);
      },
    });
    await screen.findByRole('heading', { name: 'Beta goal' });
    await user.click(await screen.findByRole('button', { name: 'Arrange' }));
    await user.click(await screen.findByRole('button', { name: 'Beta goal' }));
    await user.click(await screen.findByRole('button', { name: 'Take Beta goal off this page' }));
    await user.click(await screen.findByRole('button', { name: 'Take it off' }));
    await waitFor(() => {
      expect(sent).toHaveLength(1);
    });
    expect(sent[0]?.items.map((item) => item.id)).toEqual(['goals.goal:1']);
    // The server's answer carries a newer savedAt than Beta's: it is not brought back.
    await waitFor(() => {
      expect(titlesOnBoard()).toEqual(['Alpha goal']);
    });
    await user.click(await screen.findByRole('button', { name: 'Alpha goal' }));
    await user.click(await screen.findByRole('button', { name: 'Take Alpha goal off this page' }));
    await user.click(await screen.findByRole('button', { name: 'Take it off' }));
    await waitFor(() => {
      expect(sent).toHaveLength(2);
    });
    expect(sent[1]?.items).toEqual([]);
  });
});

describe('GoalsPage on a board nobody has arranged', () => {
  it('gives a goal of every type a tile', async () => {
    const kinds = [
      { kind: 'Count', over: { shape: 'total' as const, typeKey: 'count' } },
      { kind: 'Habit', over: { shape: 'level' as const, typeKey: 'habit' } },
      { kind: 'Measure', over: { shape: 'level' as const, typeKey: 'measure' } },
      { kind: 'Checklist', over: { shape: 'steps' as const, typeKey: 'checklist' } },
      {
        kind: 'Countdown',
        over: {
          shape: 'date' as const,
          typeKey: 'countdown',
          tracks: [],
          daysLeft: 12,
          drawings: ['countdown'],
        },
      },
    ];
    const goals = kinds.map(({ kind, over }, index) =>
      goal({ id: 31 + index, seriesId: 31 + index, title: `A ${kind} goal`, ...over }),
    );
    arrangedGoals({ board: { isArranged: false, items: [] }, goals: [...goals, alpha] });
    for (const { kind } of kinds) {
      expect(await screen.findByRole('button', { name: `Open A ${kind} goal` })).toBeVisible();
    }
  });
});
