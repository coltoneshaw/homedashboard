import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { GoalChange, GoalNew } from '@/lib/wire';
import { refuse, renderAdmin } from '@/test/renderUi';
import {
  goal,
  goalContainer,
  goalContainerList,
  goalContainerReference,
  goalDetail,
  goalEntryList,
  goalList,
  goalType,
  goalTypeList,
} from '@/test/wireFixtures';
import { eachSeries } from '@/test/goalSeries';
import { goalsModule } from './module';

function serverWith(
  options: { onMake?: () => Response; onChange?: () => Response; onDelete?: () => Response } = {},
) {
  const deleted: string[] = [];
  const made: GoalNew[] = [];
  const changed: { id: string; change: GoalChange }[] = [];
  const closed = goal({ id: 22, title: 'Learn to swim', state: 'closed', outcome: 'missed' });
  const mine = goal({ id: 23, title: 'Swim a mile', ownerIds: [1], supportIds: [2] });
  const api = {
    'GET /goals': ({ query }: { query: URLSearchParams }) =>
      goalList({
        goals:
          query.get('state') === 'closed'
            ? [closed]
            : [
                goal({
                  ownerIds: [],
                  supportIds: [],
                  audience: 'household',
                  title: 'Read twelve books',
                }),
                mine,
              ],
      }),
    'GET /goal-types': () =>
      goalTypeList({
        types: [
          goalType(),
          goalType({ key: 'date', label: 'Date', shape: 'date', frames: ['by_date'] }),
        ],
      }),
    'GET /goal-containers': () =>
      goalContainerList({
        containers: [
          ...goalContainerList().containers,
          goalContainer({ id: 3, name: 'Keep moving' }),
        ],
      }),
    'DELETE /goals/{id}': ({ path }: { path: Record<string, string> }) => {
      deleted.push(path['id'] ?? '');
      return options.onDelete?.();
    },
    'POST /goals': ({ body }: { body: GoalNew }) => {
      made.push(body);
      return options.onMake?.() ?? goalDetail();
    },
    'PATCH /goals/{id}': ({ path, body }: { path: Record<string, string>; body: GoalChange }) => {
      const { id = '' } = path;
      changed.push({ id, change: body });
      return options.onChange?.() ?? goalDetail();
    },
  };
  return { api, made, changed, deleted };
}

async function openRow(title: string) {
  await userEvent.click(await screen.findByRole('button', { name: `Edit ${title}` }));
  return screen.findByRole('dialog', { name: `Edit ${title}` });
}

const pick = (dialog: HTMLElement, group: string, name: string) =>
  userEvent.click(
    within(within(dialog).getByRole('group', { name: group })).getByRole('button', { name }),
  );

describe('GoalsAdmin goal name', () => {
  it('opens the goal sheet, for a closed goal too', async () => {
    renderAdmin(goalsModule, 'goals', {
      api: {
        ...serverWith().api,
        ...eachSeries(() => goalDetail({ title: 'Learn to swim', state: 'closed' })),
        'GET /goals/{id}/entries': () => goalEntryList(),
      },
    });
    await userEvent.click(await screen.findByRole('button', { name: 'Learn to swim' }));
    expect(await screen.findByText('What has happened')).toBeVisible();
  });
});

describe('GoalsAdmin pillar', () => {
  it('shows a child pillar by its own name with its parent as a quiet second line', async () => {
    const server = serverWith();
    renderAdmin(goalsModule, 'goals', {
      api: {
        ...server.api,
        'GET /goal-containers': () =>
          goalContainerList({
            containers: [
              goalContainer({
                id: 5,
                parentId: 3,
                depth: 3,
                name: 'Time with the kids',
                path: [
                  goalContainerReference(),
                  goalContainerReference({ id: 3, name: 'Keep moving' }),
                  goalContainerReference({ id: 5, name: 'Time with the kids' }),
                ],
              }),
              goalContainer({ id: 3, name: 'Keep moving' }),
              ...goalContainerList().containers,
            ],
          }),
        'GET /goals': () =>
          goalList({ goals: [goal({ containerId: 5, title: 'Camp out', ownerIds: [] })] }),
      },
    });
    const row = await screen.findByRole('row', { name: /Camp out/ });
    expect(row).toHaveTextContent('Time with the kids');
    expect(row).toHaveTextContent('Keep moving');
    expect(row).not.toHaveTextContent('Keep moving / Time with the kids');
  });
});

describe('GoalsAdmin delete', () => {
  it('asks first, then deletes once', async () => {
    const server = serverWith();
    renderAdmin(goalsModule, 'goals', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Delete Read twelve books' }));
    const ask = await screen.findByRole('dialog', { name: 'Delete Read twelve books?' });
    expect(server.deleted).toEqual([]);
    await userEvent.dblClick(within(ask).getByRole('button', { name: 'Delete' }));
    await waitFor(() => {
      expect(server.deleted).toEqual(['21']);
    });
  });

  it('keeps nothing from a goal it may not delete: says why in the server words', async () => {
    const sentence = 'This goal has entries. Close it instead.';
    const server = serverWith({ onDelete: () => refuse(409, sentence) });
    renderAdmin(goalsModule, 'goals', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Delete Read twelve books' }));
    const ask = await screen.findByRole('dialog', { name: 'Delete Read twelve books?' });
    await userEvent.click(within(ask).getByRole('button', { name: 'Delete' }));
    // The question stays open and says why, in view.
    expect(await within(ask).findByText(sentence)).toBeVisible();
    await userEvent.click(within(ask).getByRole('button', { name: 'Keep it' }));
    expect(await screen.findByRole('row', { name: /Read twelve books/ })).toBeVisible();
  });

  it('does nothing when the question is answered with Keep it', async () => {
    const server = serverWith();
    renderAdmin(goalsModule, 'goals', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Delete Read twelve books' }));
    const ask = await screen.findByRole('dialog', { name: 'Delete Read twelve books?' });
    await userEvent.click(within(ask).getByRole('button', { name: 'Keep it' }));
    expect(server.deleted).toEqual([]);
  });
});

describe('GoalsAdmin', () => {
  it('lists the goals, the closed ones too, and whose they are', async () => {
    renderAdmin(goalsModule, 'goals', { api: serverWith().api });
    expect(await screen.findByRole('row', { name: /Read twelve books/ })).toHaveTextContent(
      'Whole family',
    );
    expect(screen.getByRole('row', { name: /Learn to swim/ })).toHaveTextContent('Closed');
  });

  it.each([
    { name: 'a count with a day is by a date', kind: 'Count', due: '2027-03-01', frame: 'by_date' },
    { name: 'a count with no day is for the year', kind: 'Count', due: '', frame: 'year' },
  ])('adds a goal: $name', async ({ kind, due, frame }) => {
    const server = serverWith();
    renderAdmin(goalsModule, 'goals', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Goal' }), 'Camp out');
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Kind' }), kind);
    await userEvent.type(within(dialog).getByRole('textbox', { name: /Target/ }), '12');
    if (due !== '') {
      await userEvent.selectOptions(within(dialog).getByLabelText('Time frame'), 'By a day');
    }
    if (due !== '') await userEvent.type(within(dialog).getByLabelText(/By when/), due);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await screen.findByRole('row', { name: /Read twelve books/ });
    expect(server.made).toHaveLength(1);
    expect(server.made[0]).toMatchObject({
      title: 'Camp out',
      typeKey: 'count',
      frame,
      rhythm: 'month',
      targetMilli: 12_000,
      audience: 'household',
      ownerIds: [],
    });
  });

  it('asks for a target before it sends a count', async () => {
    const server = serverWith();
    renderAdmin(goalsModule, 'goals', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add goal' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add goal' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: 'Goal' }), 'Camp out');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('Target (books) is needed')).toBeVisible();
    expect(server.made).toHaveLength(0);
  });

  it.each([
    {
      name: 'closes a goal with how it ended',
      title: 'Read twelve books',
      pick: 'Closed',
      outcome: 'Missed',
      sent: { state: 'closed', outcome: 'missed' },
    },
    {
      name: 'opens a closed goal again',
      title: 'Learn to swim',
      pick: 'Open',
      outcome: undefined,
      sent: { state: 'active' },
    },
  ])('$name', async ({ title, pick, outcome, sent }) => {
    const server = serverWith();
    renderAdmin(goalsModule, 'goals', { api: server.api });
    const dialog = await openRow(title);
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: 'Status' }), pick);
    if (outcome !== undefined) {
      await userEvent.selectOptions(
        within(dialog).getByRole('combobox', { name: 'How it ended' }),
        outcome,
      );
    }
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await screen.findByRole('row', { name: new RegExp(title) });
    expect(server.changed).toEqual([{ id: title === 'Learn to swim' ? '22' : '21', change: sent }]);
  });

  it.each([
    { name: 'a goal that is refused', sentence: 'Give it a target.', adding: true },
    { name: 'a change that is refused', sentence: 'That goal is closed.', adding: false },
  ])('says why $name', async ({ sentence, adding }) => {
    const server = serverWith({
      onMake: () => refuse(422, sentence),
      onChange: () => refuse(409, sentence),
    });
    renderAdmin(goalsModule, 'goals', { api: server.api });
    if (adding) {
      await userEvent.click(await screen.findByRole('button', { name: 'Add goal' }));
    }
    const dialog = adding
      ? await screen.findByRole('dialog', { name: 'Add goal' })
      : await openRow('Read twelve books');
    const goalField = within(dialog).getByRole('textbox', { name: 'Goal' });
    await userEvent.clear(goalField);
    await userEvent.type(goalField, 'Camp out');
    if (adding) {
      await userEvent.type(within(dialog).getByRole('textbox', { name: /Target/ }), '4');
    }
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    // The dialog stays open with what was typed, and says why.
    expect(await within(dialog).findByText(sentence)).toBeVisible();
    expect(within(dialog).getByRole('textbox', { name: 'Goal' })).toHaveValue('Camp out');
  });

  it.each([
    { name: 'adds an owner', group: 'Whose', who: 'Fi', sent: { ownerIds: [1, 3] } },
    { name: 'adds a supporter', group: 'Helping', who: 'Wren', sent: { supportIds: [2, 4] } },
  ])('$name', async ({ group, who, sent }) => {
    const server = serverWith();
    renderAdmin(goalsModule, 'goals', { api: server.api });
    const dialog = await openRow('Swim a mile');
    await pick(dialog, group, who);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await screen.findByRole('row', { name: /Swim a mile/ });
    expect(server.changed).toEqual([{ id: '23', change: sent }]);
  });

  it('moves a supporter to owner', async () => {
    const server = serverWith();
    renderAdmin(goalsModule, 'goals', { api: server.api });
    const dialog = await openRow('Swim a mile');
    await pick(dialog, 'Whose', 'Jo');
    expect(
      within(within(dialog).getByRole('group', { name: 'Helping' })).getByRole('button', {
        name: 'Jo',
      }),
    ).toHaveAttribute('aria-pressed', 'false');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    await screen.findByRole('row', { name: /Swim a mile/ });
    expect(server.changed).toEqual([{ id: '23', change: { ownerIds: [1, 2], supportIds: [] } }]);
  });

  it('keeps the dialog open with the picks when the last owner is taken off', async () => {
    const server = serverWith();
    renderAdmin(goalsModule, 'goals', { api: server.api });
    const dialog = await openRow('Swim a mile');
    await pick(dialog, 'Whose', 'Alex');
    await userEvent.click(within(dialog).getByRole('button', { name: 'Save' }));
    expect(await within(dialog).findByText('Whose is needed')).toBeVisible();
    expect(dialog).toBeVisible();
    expect(
      within(within(dialog).getByRole('group', { name: 'Helping' })).getByRole('button', {
        name: 'Jo',
      }),
    ).toHaveAttribute('aria-pressed', 'true');
    expect(server.changed).toHaveLength(0);
  });

  it('shows no pickers on a goal for the whole family, and no kind on any edit', async () => {
    renderAdmin(goalsModule, 'goals', { api: serverWith().api });
    const dialog = await openRow('Read twelve books');
    expect(within(dialog).queryByRole('group', { name: 'Whose' })).not.toBeInTheDocument();
    expect(within(dialog).queryByRole('combobox', { name: 'Kind' })).not.toBeInTheDocument();
  });
});
