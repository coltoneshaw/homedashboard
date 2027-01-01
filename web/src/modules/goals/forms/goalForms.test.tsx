import { act, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Goal, GoalChange, GoalNew } from '@/lib/wire';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule, renderUi, refuse, stubApi } from '@/test/renderUi';
import {
  goal,
  goalAmountsOpen,
  goalDetail,
  goalTrack,
  goalType,
  goalTypeList,
  goalUnit,
  personList,
} from '@/test/wireFixtures';
import { eachSeries } from '@/test/goalSeries';
import type { Stubs } from '@/test/stubApi';
import { GoalSheetView } from '../GoalSheetView';
import { goalsModule } from '../module';
import { GoalFormDialog } from './GoalFormDialog';

const user = userEvent.setup({ delay: null });

/**
The Add goal form on its own, as the home page's Add goal opens it: what the
form sends does not need the page around it, and the page is the slow part.
The first tests in Add goal open it from the page.
*/
async function openAddGoal(api: Stubs) {
  stubApi(api);
  renderUi(<GoalFormDialog isOpen onClose={vi.fn()} />);
  const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
  // The kinds come from the server; a new goal starts as a Count, with a target.
  await within(dialog).findByRole('textbox', { name: /Target/ });
  return dialog;
}

function writes() {
  const made: GoalNew[] = [];
  const changed: { id: string | undefined; change: GoalChange }[] = [];
  return {
    made,
    changed,
    api: {
      'POST /goals': ({ body }: { body: GoalNew }) => {
        made.push(body);
        return goalDetail();
      },
      'PATCH /goals/{id}': ({ path, body }: { path: Record<string, string>; body: GoalChange }) => {
        changed.push({ id: path['id'], change: body });
        return goalDetail();
      },
    },
  };
}

describe('Add goal', () => {
  it.each([
    { who: 'parent', at: '/goals', isShown: true },
    { who: 'parent', at: '/goals/3', isShown: true },
    { who: 'kid', at: '/goals', isShown: false },
    { who: 'kid', at: '/goals/3', isShown: false },
    { who: 'wall', at: '/goals', isShown: true },
    { who: 'wall', at: '/goals/3', isShown: true },
  ] as const)('is $isShown for a $who at $at', async ({ who, at, isShown }) => {
    renderModule(goalsModule, { at, who, api: goalsStubs() });
    await screen.findByRole('heading', { name: /Goals|goals/ });
    if (isShown) {
      expect(await screen.findByRole('button', { name: 'Add goal' })).toBeVisible();
      return;
    }
    // A parent's or a wall's button comes with the session: give it the time
    // that takes, so a kid's missing one is not just early.
    await new Promise((resolve) => {
      setTimeout(resolve, 200);
    });
    expect(screen.queryByRole('button', { name: 'Add goal' })).toBeNull();
  });

  it('makes a goal for the whole family from the home page', async () => {
    const { made, api } = writes();
    renderModule(goalsModule, { at: '/goals', api: { ...goalsStubs(), ...api } });
    await user.click(await screen.findByRole('button', { name: 'Add goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Read more');
    await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '12');
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    await waitFor(() => {
      expect(made).toHaveLength(1);
    });
    expect(made[0]).toMatchObject({
      title: 'Read more',
      audience: 'household',
      ownerIds: [],
      targetMilli: 12_000,
      frame: 'year',
    });
  });

  it("starts a person's page goal as theirs", async () => {
    const { made, api } = writes();
    renderModule(goalsModule, { at: '/goals/3', api: { ...goalsStubs(), ...api } });
    await user.click(await screen.findByRole('button', { name: 'Add goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Swim');
    await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '5');
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    await waitFor(() => {
      expect(made[0]).toMatchObject({ audience: 'people', ownerIds: [3] });
    });
  });

  it('asks for a title and a number before it sends', async () => {
    const { made, api } = writes();
    const dialog = await openAddGoal({ ...goalsStubs(), ...api });
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    expect(await within(dialog).findByText('Goal is needed')).toBeVisible();
    expect(made).toHaveLength(0);
  });

  const kinds = {
    count: goalType({ unit: goalUnit({ label: '' }) }),
    habit: goalType({
      key: 'habit',
      label: 'Habit',
      frames: ['repeating'],
      periods: ['day', 'week', 'month'],
      rhythms: ['each', 'day', 'week', 'month'],
      unit: goalUnit({ label: 'times' }),
    }),
    measure: goalType({
      key: 'measure',
      label: 'Measure',
      shape: 'level',
      frames: ['by_date', 'year', 'open'],
      periods: [],
      unit: goalUnit({ label: '' }),
    }),
    checklist: goalType({
      key: 'checklist',
      label: 'Checklist',
      shape: 'steps',
      frames: ['by_date', 'year', 'open'],
      periods: [],
      rhythms: ['each'],
    }),
    countdown: goalType({
      key: 'countdown',
      label: 'Countdown',
      shape: 'date',
      frames: ['by_date'],
      periods: [],
      rhythms: [],
    }),
  };

  const kindKeys = new Set([
    'frame',
    'rhythm',
    'period',
    'targetMilli',
    'startMilli',
    'unitLabel',
    'dueOn',
    'steps',
  ]);
  const kindPart = (body: GoalNew) =>
    Object.fromEntries(Object.entries(body).filter(([key]) => kindKeys.has(key)));

  it.each([
    {
      name: 'a Count for the year',
      kind: 'Count',
      fill: { Target: '10' },
      sent: { frame: 'year', rhythm: 'month', targetMilli: 10_000 },
    },
    {
      name: 'a Count that repeats, asked once how often',
      kind: 'Count',
      pick: { 'Time frame': 'Repeats', 'How often': 'Each month' },
      fill: { Target: '3', Unit: 'books' },
      sent: {
        frame: 'repeating',
        period: 'month',
        rhythm: 'month',
        targetMilli: 3000,
        unitLabel: 'books',
      },
    },
    {
      name: 'a Habit',
      kind: 'Habit',
      fill: { Target: '4' },
      sent: { frame: 'repeating', period: 'week', rhythm: 'week', targetMilli: 4000 },
    },
    {
      name: 'a Measure with no end',
      kind: 'Measure',
      pick: { 'Time frame': 'No end' },
      fill: { Target: '165', 'Starts at': '180', Unit: 'lb' },
      sent: {
        frame: 'open',
        rhythm: 'whole',
        targetMilli: 165_000,
        startMilli: 180_000,
        unitLabel: 'lb',
      },
    },
    {
      name: 'a Checklist',
      kind: 'Checklist',
      fill: { Steps: 'Book the tent\n\n Pack the car ' },
      sent: {
        frame: 'year',
        steps: [
          { title: 'Book the tent', isGate: false },
          { title: 'Pack the car', isGate: false },
        ],
      },
    },
    {
      name: 'a Countdown',
      kind: 'Countdown',
      fill: { 'By when': '2027-07-12' },
      sent: { frame: 'by_date', dueOn: '2027-07-12' },
    },
    {
      name: 'a Checklist after a Count was started',
      kind: 'Checklist',
      first: { kind: 'Count', fill: { Target: '9', Unit: 'books' } },
      fill: { Steps: 'One' },
      sent: { frame: 'year', steps: [{ title: 'One', isGate: false }] },
    },
    {
      name: 'a Countdown after a Count was started',
      kind: 'Countdown',
      first: { kind: 'Count', fill: { Target: '9', Unit: 'books' } },
      fill: { 'By when': '2027-07-12' },
      sent: { frame: 'by_date', dueOn: '2027-07-12' },
    },
  ] as {
    name: string;
    kind: string;
    first?: { kind: string; fill: Record<string, string> };
    pick?: Record<string, string>;
    fill: Record<string, string>;
    sent: Partial<GoalNew>;
  }[])('saves $name with exactly what the server takes', async (row) => {
    const { kind, first, pick = {}, fill, sent } = row;
    const { made, api } = writes();
    const dialog = await openAddGoal({
      ...goalsStubs(),
      ...api,
      'GET /goal-types': () => goalTypeList({ types: Object.values(kinds) }),
    });
    const typeInto = async (values: Record<string, string>) => {
      for (const [label, text] of Object.entries(values)) {
        await user.type(within(dialog).getByLabelText(new RegExp(`^${label}`)), text);
      }
    };
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Something');
    if (first) {
      await user.selectOptions(within(dialog).getByLabelText('Kind'), first.kind);
      await typeInto(first.fill);
    }
    await user.selectOptions(within(dialog).getByLabelText('Kind'), kind);
    for (const [label, option] of Object.entries(pick)) {
      await user.selectOptions(within(dialog).getByLabelText(label), option);
    }
    await typeInto(fill);
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    await waitFor(() => {
      expect(made).toHaveLength(1);
    });
    const [body] = made;
    expect(body?.typeKey).toBe(kind.toLowerCase());
    expect(body ? kindPart(body) : undefined).toEqual(sent);
  });

  it('keeps the form open with its values when the server refuses', async () => {
    const dialog = await openAddGoal({
      ...goalsStubs(),
      'POST /goals': () => refuse(422, 'Give it a target.'),
    });
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Swim');
    await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '5');
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    expect(await within(dialog).findByText('Give it a target.')).toBeVisible();
    expect(within(dialog).getByRole('textbox', { name: /Goal/ })).toHaveValue('Swim');
  });

  it.each([
    {
      frame: 'This year',
      shows: ['Check pace'],
      hides: ['How often'],
      paces: ['Each week', 'Each month'],
    },
    { frame: 'Repeats', shows: ['How often'], hides: ['Check pace'], paces: [] },
    { frame: 'No end', shows: [], hides: ['How often', 'Check pace'], paces: [] },
  ])('asks $shows for $frame and not $hides', async ({ frame, shows, hides, paces }) => {
    const dialog = await openAddGoal({
      ...goalsStubs(),
      'GET /goal-types': () => goalTypeList({ types: [kinds.count] }),
    });
    await user.selectOptions(within(dialog).getByLabelText('Time frame'), frame);
    for (const label of shows) expect(within(dialog).getByLabelText(label)).toBeInTheDocument();
    for (const label of hides)
      expect(within(dialog).queryByLabelText(label)).not.toBeInTheDocument();
    const checked = within(dialog).queryByLabelText('Check pace');
    if (!checked) return;
    const options = within(checked).getAllByRole('option');
    expect(options.map((each) => each.textContent)).toEqual(paces);
  });

  it.each([
    { field: /Goal/, long: 81, says: 'Use 80 characters or fewer' },
    { field: /Why it matters/, long: 301, says: 'Use 300 characters or fewer' },
  ])('refuses $field longer than the server allows', async ({ field, long, says }) => {
    const { made, api } = writes();
    const dialog = await openAddGoal({ ...goalsStubs(), ...api });
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Swim');
    await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '5');
    await user.click(within(dialog).getByRole('textbox', { name: field }));
    await user.paste('x'.repeat(long));
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    expect(await within(dialog).findByText(says)).toBeVisible();
    expect(made).toHaveLength(0);
  });
});

function sheetServer(
  can: Partial<Goal['can']>,
  {
    state = 'active',
    continues,
  }: {
    state?: 'active' | 'done' | 'closed';
    continues?:
      | { continuesGoalId: number; continuesKind: 'repeat' | 'replacement' }
      | { continuedByGoalId: number }
      | undefined;
  } = {},
) {
  const { made, changed, api } = writes();
  const detail = goalDetail({
    ...goal({ id: 1, seriesId: 1, state, ...continues }),
    can: { ...goal().can, ...can },
  });
  return {
    made,
    changed,
    detail,
    api: {
      ...goalsStubs(),
      'GET /people': () => personList(),
      ...eachSeries(() => detail),
      ...api,
    },
  };
}

describe('the goal sheet', () => {
  it.each([
    { name: 'a parent', canManage: true },
    { name: 'a reader who may not, with no session here', canManage: false },
  ])('shows Edit and End goal only to $name when $canManage', async ({ canManage }) => {
    stubApi(sheetServer({ canManage }).api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await screen.findByText('About this goal');
    expect(screen.queryByRole('button', { name: 'Edit this goal' }) !== null).toBe(canManage);
    expect(screen.queryByRole('button', { name: 'End goal' }) !== null).toBe(canManage);
  });

  it('changes only what was edited', async () => {
    const { changed, api } = sheetServer({ canManage: true });
    stubApi(api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit goal' });
    const title = within(dialog).getByRole('textbox', { name: /Goal/ });
    await user.clear(title);
    await user.type(title, 'Read thirteen books');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(changed).toEqual([{ id: '1', change: { title: 'Read thirteen books' } }]);
    });
  });

  it.each([
    { name: 'a repeat', continues: { continuesGoalId: 9, continuesKind: 'repeat' }, isShown: true },
    {
      name: 'the first goal of a series, which later goals repeat',
      continues: { continuedByGoalId: 12 },
      isShown: true,
    },
    {
      name: 'a replacement, which is in the series too',
      continues: { continuesGoalId: 9, continuesKind: 'replacement' },
      isShown: true,
    },
    { name: 'a one-off', continues: undefined, isShown: false },
  ] as const)(
    'says the area moves every repeat for $name: $isShown',
    async ({ continues, isShown }) => {
      stubApi(sheetServer({ canManage: true }, { continues }).api);
      renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
      await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
      const dialog = await screen.findByRole('dialog', { name: 'Edit goal' });
      expect(within(dialog).queryByText('Moves every repeat') !== null).toBe(isShown);
    },
  );

  it.each([
    { name: 'a total logged by hand', canLogByHand: true, isTick: true },
    { name: 'one not logged by hand', canLogByHand: false, isTick: false },
  ])('offers Button, and Show under + only for $name', async ({ canLogByHand, isTick }) => {
    const { changed, api } = sheetServer({ canManage: true, canLogByHand });
    stubApi(api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit goal' });
    await user.type(within(dialog).getByRole('textbox', { name: 'Button' }), 'Drank water');
    const tick = within(dialog).queryByRole('switch', { name: 'Show under +' });
    expect(tick !== null).toBe(isTick);
    if (tick) await user.click(tick);
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(changed).toEqual([
        { id: '1', change: { logLabel: 'Drank water', ...(isTick && { isUnderPlus: true }) } },
      ]);
    });
  });

  it('shows no kind to change', async () => {
    stubApi(sheetServer({ canManage: true }).api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit goal' });
    expect(within(dialog).queryByLabelText('Kind')).not.toBeInTheDocument();
  });

  it('closes a goal with how it ended', async () => {
    const { changed, api } = sheetServer({ canManage: true });
    stubApi(api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'End goal' }));
    const dialog = await screen.findByRole('dialog', { name: /End/ });
    await user.selectOptions(within(dialog).getByLabelText('How did it end?'), 'dropped');
    await user.click(within(dialog).getByRole('button', { name: 'End goal' }));
    await waitFor(() => {
      expect(changed).toEqual([{ id: '1', change: { state: 'closed', outcome: 'dropped' } }]);
    });
  });

  it.each([
    { state: 'active' as const, outcome: 'missed' },
    { state: 'done' as const, outcome: 'reached' },
  ])('ends a goal that is $state as $outcome when left as offered', async ({ state, outcome }) => {
    const { changed, api } = sheetServer({ canManage: true }, { state });
    stubApi(api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'End goal' }));
    const dialog = await screen.findByRole('dialog', { name: /End/ });
    await user.click(within(dialog).getByRole('button', { name: 'End goal' }));
    await waitFor(() => {
      expect(changed).toEqual([{ id: '1', change: { state: 'closed', outcome } }]);
    });
  });

  it('offers how it ends from the state when End goal is pressed, not when the sheet loaded', async () => {
    const { changed, detail, api } = sheetServer({ canManage: true }, { state: 'done' });
    stubApi(api);
    const { client } = renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await screen.findByRole('button', { name: 'End goal' });
    detail.state = 'active';
    await act(() => client.refetchQueries());
    await user.click(screen.getByRole('button', { name: 'End goal' }));
    const dialog = await screen.findByRole('dialog', { name: /End/ });
    await user.click(within(dialog).getByRole('button', { name: 'End goal' }));
    await waitFor(() => {
      expect(changed).toEqual([{ id: '1', change: { state: 'closed', outcome: 'missed' } }]);
    });
  });

  it('says an ended goal has ended where its pace was', async () => {
    stubApi(sheetServer({ canManage: true }, { state: 'closed' }).api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    expect(await screen.findByText('Ended')).toBeVisible();
    expect(screen.queryByText('No pace set')).not.toBeInTheDocument();
  });

  it('opens a closed goal again', async () => {
    const { changed, api } = sheetServer({ canManage: true }, { state: 'closed' });
    stubApi(api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'Open again' }));
    await waitFor(() => {
      expect(changed).toEqual([{ id: '1', change: { state: 'active' } }]);
    });
  });

  it('shows no Edit on a closed goal', async () => {
    stubApi(sheetServer({ canManage: true }, { state: 'closed' }).api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await screen.findByRole('button', { name: 'Open again' });
    expect(screen.queryByRole('button', { name: 'Edit this goal' })).not.toBeInTheDocument();
  });

  it('cannot clear the date a goal has', async () => {
    stubApi(sheetServer({ canManage: true }).api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit goal' });
    expect(within(dialog).getByLabelText(/By when/)).toBeRequired();
    expect(within(dialog).queryByRole('button', { name: /clear/i })).not.toBeInTheDocument();
  });
});

function pacedServer(
  rhythms: string[] = ['week', 'month', 'quarter', 'year', 'whole'],
  weekdays = 0,
) {
  const { changed, api } = writes();
  const detail = goalDetail({
    ...goal({ id: 1, seriesId: 1, state: 'active', rhythm: 'month', weekdays }),
    can: { ...goal().can, canManage: true },
  });
  return {
    changed,
    api: {
      ...goalsStubs(),
      'GET /people': () => personList(),
      'GET /goal-types': () => goalTypeList({ types: [goalType({ rhythms })] }),
      ...eachSeries(() => detail),
      ...api,
    },
  };
}

describe('how often, in Edit goal', () => {
  it.each([
    { name: 'a kind with several paces', rhythms: ['week', 'month'], weekdays: 0, isShown: true },
    { name: 'a kind with only the pace it has', rhythms: ['month'], weekdays: 0, isShown: false },
    { name: 'a goal on set days', rhythms: ['week', 'month'], weekdays: 21, isShown: false },
  ])('shows How often for $name: $isShown', async ({ rhythms, weekdays, isShown }) => {
    const dialog = await openEdit(pacedServer(rhythms, weekdays));
    expect(within(dialog).queryByLabelText('How often') !== null).toBe(isShown);
    expect(within(dialog).queryByLabelText('The streak')).not.toBeInTheDocument();
  });

  it('asks about the streak only once how often is changed, and sends the answer with it', async () => {
    const server = pacedServer();
    const dialog = await openEdit(server);
    await user.selectOptions(within(dialog).getByLabelText('How often'), 'Each week');
    await user.selectOptions(within(dialog).getByLabelText('The streak'), 'Start again from today');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.changed).toEqual([
        { id: '1', change: { rhythm: 'week', isStreakKept: false } },
      ]);
    });
  });

  it('keeps the streak unless asked otherwise', async () => {
    const server = pacedServer();
    const dialog = await openEdit(server);
    await user.selectOptions(within(dialog).getByLabelText('How often'), 'Each quarter');
    expect(within(dialog).getByLabelText('The streak')).toHaveValue('keep');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.changed).toEqual([
        { id: '1', change: { rhythm: 'quarter', isStreakKept: true } },
      ]);
    });
  });

  it('sends neither when how often is changed and put back', async () => {
    const server = pacedServer();
    const dialog = await openEdit(server);
    await user.selectOptions(within(dialog).getByLabelText('How often'), 'Each week');
    await user.selectOptions(within(dialog).getByLabelText('How often'), 'Each month');
    expect(within(dialog).queryByLabelText('The streak')).not.toBeInTheDocument();
    const title = within(dialog).getByRole('textbox', { name: /Goal/ });
    await user.clear(title);
    await user.type(title, 'Read more');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.changed).toEqual([{ id: '1', change: { title: 'Read more' } }]);
    });
  });
});

describe('the target, in Edit goal', () => {
  it('shows the target the goal has, and sends a new one with nothing else', async () => {
    const server = pacedServer();
    const dialog = await openEdit(server);
    const target = within(dialog).getByLabelText(/^Target/);
    expect(target).toHaveValue('12');
    await user.clear(target);
    await user.type(target, '15.5');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.changed).toEqual([{ id: '1', change: { targetMilli: 15_500 } }]);
    });
  });

  it('says when a new target starts to count, only once it is changed', async () => {
    const dialog = await openEdit(pacedServer());
    expect(within(dialog).queryByText('Counts from next month')).not.toBeInTheDocument();
    const target = within(dialog).getByLabelText(/^Target/);
    await user.clear(target);
    await user.type(target, '9');
    expect(within(dialog).getByText('Counts from next month')).toBeVisible();
    await user.clear(target);
    await user.type(target, '12');
    expect(within(dialog).queryByText('Counts from next month')).not.toBeInTheDocument();
  });

  it('sends no target when it is left as it was', async () => {
    const server = pacedServer();
    const dialog = await openEdit(server);
    const title = within(dialog).getByRole('textbox', { name: /Goal/ });
    await user.clear(title);
    await user.type(title, 'Read more');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.changed).toEqual([{ id: '1', change: { title: 'Read more' } }]);
    });
  });

  it('refuses a target that is not a number', async () => {
    const server = pacedServer();
    const dialog = await openEdit(server);
    const target = within(dialog).getByLabelText(/^Target/);
    await user.clear(target);
    await user.type(target, 'lots');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('Write a number, like 12')).toBeVisible();
    expect(server.changed).toEqual([]);
  });

  it('has no target to change on a goal that has none', async () => {
    const { api } = writes();
    const detail = goalDetail({
      ...goal({ id: 1, seriesId: 1, state: 'active' }),
      tracks: [
        goalTrack({
          amounts: goalAmountsOpen({ beside: '' }),
        }),
      ],
      can: { ...goal().can, canManage: true },
    });
    const dialog = await openEdit({
      api: {
        ...goalsStubs(),
        'GET /people': () => personList(),
        ...eachSeries(() => detail),
        ...api,
      },
    });
    expect(within(dialog).queryByLabelText(/^Target/)).not.toBeInTheDocument();
  });
});

describe('what the server refuses', () => {
  it.each([
    { write: 'add', says: 'A goal for people needs an owner.' },
    { write: 'edit', says: 'Only a parent can change a goal.' },
    { write: 'close', says: 'This goal is closed.' },
    { write: 'reopen', says: 'A goal that was replaced stays closed.' },
  ] as const)('shows the refusal of $write', async ({ write, says }) => {
    const server = sheetServer(
      { canManage: true },
      { state: write === 'reopen' ? 'closed' : 'active' },
    );
    const refused = {
      ...server.api,
      'POST /goals': () => refuse(422, says),
      'PATCH /goals/{id}': () => refuse(403, says),
    };
    if (write === 'add') {
      const dialog = await openAddGoal(refused);
      await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Swim');
      await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '5');
      await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
      expect(await within(dialog).findByText(says)).toBeVisible();
      return;
    }
    stubApi(refused);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    if (write === 'reopen') {
      await user.click(await screen.findByRole('button', { name: 'Open again' }));
      expect(await screen.findByText(says)).toBeVisible();
      return;
    }
    if (write === 'edit') {
      await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
      const dialog = await screen.findByRole('dialog', { name: 'Edit goal' });
      await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), '!');
      await user.click(within(dialog).getByRole('button', { name: 'Save' }));
      expect(await within(dialog).findByText(says)).toBeVisible();
      return;
    }
    await user.click(await screen.findByRole('button', { name: 'End goal' }));
    const dialog = await screen.findByRole('dialog', { name: /End/ });
    await user.click(within(dialog).getByRole('button', { name: 'End goal' }));
    expect(await within(dialog).findByText(says)).toBeVisible();
  });
});

async function openEdit(server: { api: Parameters<typeof stubApi>[0] }) {
  stubApi(server.api);
  renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
  await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
  return screen.findByRole('dialog', { name: 'Edit goal' });
}

async function ask(extra: Parameters<typeof stubApi>[0], onClose: () => void = vi.fn()) {
  const server = sheetServer({ canManage: true });
  stubApi({ ...server.api, ...extra });
  renderUi(<GoalSheetView subject="1" onClose={onClose} />);
  await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
  const dialog = await screen.findByRole('dialog', { name: 'Edit goal' });
  await user.click(within(dialog).getByRole('button', { name: 'Delete' }));
  return {
    dialog,
    question: await screen.findByRole('dialog', { name: /^Delete .*\?$/ }),
  };
}

describe('deleting a goal from its edit', () => {
  const sentence = 'This goal has entries. Close it instead.';

  it('asks first, sends one delete for two taps and leaves the sheet', async () => {
    const deleted: string[] = [];
    const onClose = vi.fn();
    const { question } = await ask(
      {
        'DELETE /goals/{id}': ({ path }) => {
          deleted.push(path['id'] ?? '');
          return undefined;
        },
      },
      onClose,
    );
    expect(deleted).toEqual([]);
    await user.dblClick(within(question).getByRole('button', { name: 'Delete' }));
    await waitFor(() => {
      expect(onClose).toHaveBeenCalled();
    });
    expect(deleted).toHaveLength(1);
  });

  it('shows the 409 sentence in the form and keeps the goal', async () => {
    const onClose = vi.fn();
    const { dialog, question } = await ask(
      { 'DELETE /goals/{id}': () => refuse(409, sentence) },
      onClose,
    );
    await user.click(within(question).getByRole('button', { name: 'Delete' }));
    expect(await within(dialog).findByText(sentence)).toBeVisible();
    expect(onClose).not.toHaveBeenCalled();
  });

  it('offers no Delete to a reader who cannot manage the goal', async () => {
    const server = sheetServer({ canManage: false });
    stubApi(server.api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await screen.findByRole('heading', { level: 1 });
    expect(screen.queryByRole('button', { name: 'Edit this goal' })).not.toBeInTheDocument();
    expect(screen.queryByRole('button', { name: 'Delete' })).not.toBeInTheDocument();
  });
});

describe('who owns and who supports', () => {
  it.each([
    { name: 'adds an owner', role: 'Whose', tap: ['Fi'], sent: { ownerIds: [1, 3] } },
    { name: 'adds a supporter', role: 'Helping', tap: ['Wren'], sent: { supportIds: [2, 4] } },
    { name: 'takes a supporter off', role: 'Helping', tap: ['Jo'], sent: { supportIds: [] } },
    {
      name: 'moves a supporter to owner',
      role: 'Whose',
      tap: ['Jo'],
      sent: { ownerIds: [1, 2], supportIds: [] },
    },
  ])('$name', async ({ role, tap, sent }) => {
    const server = sheetServer({ canManage: true });
    const dialog = await openEdit(server);
    for (const name of tap) {
      await user.click(
        within(within(dialog).getByRole('group', { name: role })).getByRole('button', { name }),
      );
    }
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    await waitFor(() => {
      expect(server.changed).toEqual([{ id: '1', change: sent }]);
    });
  });

  it('takes a person out of Helping when they are picked in Whose', async () => {
    const server = sheetServer({ canManage: true });
    const dialog = await openEdit(server);
    const helping = within(within(dialog).getByRole('group', { name: 'Helping' }));
    expect(helping.getByRole('button', { name: 'Jo' })).toHaveAttribute('aria-pressed', 'true');
    await user.click(
      within(within(dialog).getByRole('group', { name: 'Whose' })).getByRole('button', {
        name: 'Jo',
      }),
    );
    expect(helping.getByRole('button', { name: 'Jo' })).toHaveAttribute('aria-pressed', 'false');
  });

  it('keeps the form open and sends nothing when the last owner is taken off', async () => {
    const server = sheetServer({ canManage: true });
    const dialog = await openEdit(server);
    const whose = within(dialog).getByRole('group', { name: 'Whose' });
    await user.click(within(whose).getByRole('button', { name: 'Alex' }));
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('Whose is needed')).toBeVisible();
    expect(server.changed).toHaveLength(0);
  });

  it.each(['Fi is not in this household.', 'The target cannot cross where the goal starts.'])(
    'shows the server refusal as it is: %s',
    async (sentence) => {
      const server = sheetServer({ canManage: true });
      const dialog = await openEdit({
        ...server,
        api: { ...server.api, 'PATCH /goals/{id}': () => refuse(422, sentence) },
      });
      await user.click(
        within(within(dialog).getByRole('group', { name: 'Whose' })).getByRole('button', {
          name: 'Fi',
        }),
      );
      await user.click(within(dialog).getByRole('button', { name: 'Save' }));
      expect(await within(dialog).findByText(sentence)).toBeVisible();
    },
  );

  it('sends one change for two taps on Save', async () => {
    const server = sheetServer({ canManage: true });
    const dialog = await openEdit(server);
    await user.click(
      within(within(dialog).getByRole('group', { name: 'Whose' })).getByRole('button', {
        name: 'Fi',
      }),
    );
    const save = within(dialog).getByRole('button', { name: 'Save' });
    await user.dblClick(save);
    await waitFor(() => {
      expect(server.changed).toHaveLength(1);
    });
  });

  it('leaves the pickers off a goal for the whole family', async () => {
    const server = sheetServer({ canManage: true });
    const dialog = await openEdit({
      ...server,
      api: {
        ...server.api,
        ...eachSeries(() =>
          goalDetail({
            ...goal({ id: 1, seriesId: 1, audience: 'household', ownerIds: [], supportIds: [] }),
          }),
        ),
      },
    });
    expect(within(dialog).queryByRole('group', { name: 'Whose' })).not.toBeInTheDocument();
    expect(within(dialog).queryByRole('group', { name: 'Helping' })).not.toBeInTheDocument();
  });
});
