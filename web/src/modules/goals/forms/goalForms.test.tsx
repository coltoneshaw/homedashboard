import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { resetBoards } from '@/shared/board';
import type { GoalChange, GoalNew } from '@/lib/wire';
import { goalsStubs } from '@/test/goalsHousehold';
import { renderModule, renderUi, refuse, stubApi } from '@/test/renderUi';
import { goal, goalDetail, personList } from '@/test/wireFixtures';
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
  beforeEach(() => {
    resetBoards();
  });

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

  it("shows the server's refusal in the form", async () => {
    renderModule(goalsModule, {
      at: '/goals',
      api: {
        ...goalsStubs(),
        'POST /goals': () => refuse(422, 'A goal for people needs an owner.'),
      },
    });
    await user.click(await screen.findByRole('button', { name: 'Add goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), 'Swim');
    await user.type(within(dialog).getByRole('textbox', { name: /Target/ }), '5');
    await user.click(within(dialog).getByRole('button', { name: 'Add goal' }));
    expect(await within(dialog).findByText('A goal for people needs an owner.')).toBeVisible();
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

  it("shows the server's refusal when a kid is let in by mistake", async () => {
    const server = sheetServer({ canManage: true });
    stubApi({
      ...server.api,
      'PATCH /goals/{id}': () => refuse(403, 'Only a parent can change a goal.'),
    });
    renderUi(<GoalSheetView subject="1" onClose={vi.fn()} />);
    await user.click(await screen.findByRole('button', { name: 'Edit this goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Edit goal' });
    await user.type(within(dialog).getByRole('textbox', { name: /Goal/ }), '!');
    await user.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('Only a parent can change a goal.')).toBeVisible();
  });
});
