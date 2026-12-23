import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { GoalChange, GoalNew } from '@/lib/wire';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule, renderUi, refuse, stubApi } from '@/test/renderUi';
import {
  goal,
  goalDetail,
  goalType,
  goalTypeList,
  goalUnit,
  personList,
} from '@/test/wireFixtures';
import { GoalSheetView } from '../GoalSheetView';
import { goalsModule } from '../module';

const user = userEvent.setup({ delay: null });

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
    { who: 'wall', at: '/goals', isShown: false },
  ] as const)('is $isShown for a $who at $at', async ({ who, at, isShown }) => {
    renderModule(goalsModule, { at, who, api: goalsStubs() });
    await screen.findByRole('heading', { name: /Goals|goals/ });
    await waitFor(() => {
      expect(screen.queryByRole('button', { name: 'Add goal' }) !== null).toBe(isShown);
    });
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
    renderModule(goalsModule, { at: '/goals', api: { ...goalsStubs(), ...api } });
    await user.click(await screen.findByRole('button', { name: 'Add goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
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

  it.each([
    {
      kind: 'Count',
      fill: { Target: '10' },
      sent: { typeKey: 'count', frame: 'year', rhythm: 'month', targetMilli: 10_000 },
      absent: ['period', 'steps', 'dueOn'],
    },
    {
      kind: 'Count',
      pick: { 'Time frame': 'Repeats' },
      fill: { Target: '3', Unit: 'books' },
      sent: {
        typeKey: 'count',
        frame: 'repeating',
        period: 'week',
        rhythm: 'week',
        targetMilli: 3000,
        unitLabel: 'books',
      },
      absent: ['dueOn'],
    },
    {
      kind: 'Habit',
      fill: { Target: '4' },
      sent: {
        typeKey: 'habit',
        frame: 'repeating',
        period: 'week',
        rhythm: 'week',
        targetMilli: 4000,
      },
      absent: ['unitLabel', 'dueOn'],
    },
    {
      kind: 'Measure',
      pick: { 'Time frame': 'No end' },
      fill: { Target: '165', 'Starts at': '180', Unit: 'lb' },
      sent: {
        typeKey: 'measure',
        frame: 'open',
        rhythm: 'whole',
        targetMilli: 165_000,
        startMilli: 180_000,
        unitLabel: 'lb',
      },
      absent: ['period', 'steps'],
    },
    {
      kind: 'Checklist',
      fill: { Steps: 'Book the tent\n\n Pack the car ' },
      sent: {
        typeKey: 'checklist',
        frame: 'year',
        steps: [
          { title: 'Book the tent', isGate: false },
          { title: 'Pack the car', isGate: false },
        ],
      },
      absent: ['rhythm', 'period', 'targetMilli'],
    },
    {
      kind: 'Countdown',
      fill: { 'By when': '2027-07-12' },
      sent: { typeKey: 'countdown', frame: 'by_date', dueOn: '2027-07-12' },
      absent: ['rhythm', 'period', 'targetMilli', 'steps'],
    },
  ] as {
    kind: string;
    pick?: Record<string, string>;
    fill: Record<string, string>;
    sent: Partial<GoalNew>;
    absent: string[];
  }[])(
    'saves a $kind with only what the server takes',
    async ({ kind, pick = {}, fill, sent, absent }) => {
      const { made, api } = writes();
      renderModule(goalsModule, {
        at: '/goals',
        api: {
          ...goalsStubs(),
          ...api,
          'GET /goal-types': () => goalTypeList({ types: Object.values(kinds) }),
        },
      });
      await user.click(await screen.findByRole('button', { name: 'Add goal' }));
      const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
      await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Something');
      await user.selectOptions(within(dialog).getByLabelText('Kind'), kind);
      for (const [label, option] of Object.entries(pick)) {
        await user.selectOptions(within(dialog).getByLabelText(label), option);
      }
      for (const [label, text] of Object.entries(fill)) {
        const field = within(dialog).getByLabelText(new RegExp(`^${label}`));
        await user.type(field, text);
      }
      await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
      await waitFor(() => {
        expect(made).toHaveLength(1);
      });
      expect(made[0]).toMatchObject(sent);
      for (const key of absent) {
        expect(made[0]).not.toHaveProperty(key);
      }
    },
  );

  it('keeps the form open with its values when the server refuses', async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: { ...goalsStubs(), 'POST /goals': () => refuse(422, 'Give it a target.') },
    });
    await user.click(await screen.findByRole('button', { name: 'Add goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Swim');
    await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '5');
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    expect(await within(dialog).findByText('Give it a target.')).toBeVisible();
    expect(within(dialog).getByRole('textbox', { name: /Goal/ })).toHaveValue('Swim');
  });

  it('offers only the pace a repeating goal can keep', async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: {
        ...goalsStubs(),
        'GET /goal-types': () => goalTypeList({ types: [kinds.count] }),
      },
    });
    await user.click(await screen.findByRole('button', { name: 'Add goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
    await user.selectOptions(within(dialog).getByLabelText('Time frame'), 'Repeats');
    await user.selectOptions(within(dialog).getByLabelText('Repeats'), 'Each week');
    const pace = within(dialog).getByLabelText('Keep pace');
    expect(within(pace).getByRole('option', { name: 'Each week' })).toBeInTheDocument();
    expect(within(pace).queryByRole('option', { name: 'Each month' })).not.toBeInTheDocument();
    expect(within(pace).queryByRole('option', { name: 'All at once' })).not.toBeInTheDocument();
  });

  it.each([
    { field: /Goal/, long: 81, says: 'Use 80 characters or fewer' },
    { field: /Why it matters/, long: 301, says: 'Use 300 characters or fewer' },
  ])('refuses $field longer than the server allows', async ({ field, long, says }) => {
    const { made, api } = writes();
    renderModule(goalsModule, { at: '/goals', api: { ...goalsStubs(), ...api } });
    await user.click(await screen.findByRole('button', { name: 'Add goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Swim');
    await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '5');
    await user.click(within(dialog).getByRole('textbox', { name: field }));
    await user.paste('x'.repeat(long));
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    expect(await within(dialog).findByText(says)).toBeVisible();
    expect(made).toHaveLength(0);
  });
});

function sheetServer(can: { canManage: boolean }, state: 'active' | 'closed' = 'active') {
  const { made, changed, api } = writes();
  const detail = goalDetail({
    ...goal({ id: 1, seriesId: 1, state }),
    can: { ...goal().can, ...can },
  });
  return {
    made,
    changed,
    api: {
      ...goalsStubs(),
      'GET /people': () => personList(),
      'GET /goal-series/{id}': () => detail,
      ...api,
    },
  };
}

describe('the goal sheet', () => {
  it.each([
    { name: 'a parent', canManage: true },
    { name: 'a kid or the bare wall', canManage: false },
  ])('shows Edit and Close only to $name when $canManage', async ({ canManage }) => {
    stubApi(sheetServer({ canManage }).api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await screen.findByText('About this goal');
    expect(screen.queryByRole('button', { name: 'Edit this goal' }) !== null).toBe(canManage);
    expect(screen.queryByRole('button', { name: 'Close goal' }) !== null).toBe(canManage);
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
    await user.click(await screen.findByRole('button', { name: 'Close goal' }));
    const dialog = await screen.findByRole('dialog', { name: /Close/ });
    await user.selectOptions(within(dialog).getByLabelText('How did it end?'), 'dropped');
    await user.click(within(dialog).getByRole('button', { name: 'Close goal' }));
    await waitFor(() => {
      expect(changed).toEqual([{ id: '1', change: { state: 'closed', outcome: 'dropped' } }]);
    });
  });

  it('opens a closed goal again', async () => {
    const { changed, api } = sheetServer({ canManage: true }, 'closed');
    stubApi(api);
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'Open again' }));
    await waitFor(() => {
      expect(changed).toEqual([{ id: '1', change: { state: 'active' } }]);
    });
  });

  it('shows no Edit on a closed goal', async () => {
    stubApi(sheetServer({ canManage: true }, 'closed').api);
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

describe('what the server refuses', () => {
  it.each([
    { write: 'add', says: 'A goal for people needs an owner.' },
    { write: 'edit', says: 'Only a parent can change a goal.' },
    { write: 'close', says: 'This goal is closed.' },
    { write: 'reopen', says: 'A goal that was replaced stays closed.' },
  ] as const)('shows the refusal of $write', async ({ write, says }) => {
    const server = sheetServer({ canManage: true }, write === 'reopen' ? 'closed' : 'active');
    const refused = {
      ...server.api,
      'POST /goals': () => refuse(422, says),
      'PATCH /goals/{id}': () => refuse(403, says),
    };
    if (write === 'add') {
      renderModule(goalsModule, { at: '/goals', api: refused });
      await user.click(await screen.findByRole('button', { name: 'Add goal' }));
      const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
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
    await user.click(await screen.findByRole('button', { name: 'Close goal' }));
    const dialog = await screen.findByRole('dialog', { name: /Close/ });
    await user.click(within(dialog).getByRole('button', { name: 'Close goal' }));
    expect(await within(dialog).findByText(says)).toBeVisible();
  });
});

async function openEdit(server: { api: Parameters<typeof stubApi>[0] }) {
  stubApi(server.api);
  renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
  await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
  return screen.findByRole('dialog', { name: 'Edit goal' });
}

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

  it('shows the server refusal as it is', async () => {
    const server = sheetServer({ canManage: true });
    const sentence = 'Fi is not in this household.';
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
  });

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
        'GET /goal-series/{id}': () =>
          goalDetail({
            ...goal({ id: 1, seriesId: 1, audience: 'household', ownerIds: [], supportIds: [] }),
          }),
      },
    });
    expect(within(dialog).queryByRole('group', { name: 'Whose' })).not.toBeInTheDocument();
    expect(within(dialog).queryByRole('group', { name: 'Helping' })).not.toBeInTheDocument();
  });
});
