import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { GoalContainerInput, GoalContainerChange } from '@/lib/wire';
import { refuse, renderAdmin } from '@/test/renderUi';
import { goalContainer, goalContainerList, goalContainerReference } from '@/test/wireFixtures';
import { goalsModule } from './module';

const year = () =>
  goalContainer({
    id: 1,
    name: 'Steady',
    note: 'A calm year.',
    question: 'Does it help us?',
    depth: 1,
    sortOrder: 0,
  });

function pillar(id: number, name: string) {
  return goalContainer({ id, parentId: 1, name, sortOrder: id });
}

function serverWith(containers: ReturnType<typeof goalContainer>[], refusal?: string) {
  const patched: { id: string; body: GoalContainerChange }[] = [];
  const made: GoalContainerInput[] = [];
  const top = containers.map((each) => (each.id === 1 ? { ...each, parentId: undefined } : each));
  return {
    patched,
    made,
    api: {
      'GET /goal-containers': () =>
        goalContainerList({
          containers: top.map((each) => {
            const { parentId, ...rest } = each;
            return parentId === undefined ? rest : each;
          }),
        }),
      'PUT /goal-containers/{id}': ({
        path,
        body,
      }: {
        path: Record<string, string>;
        body: GoalContainerChange;
      }) => {
        if (refusal !== undefined) return refuse(422, refusal);
        const { id = '' } = path;
        patched.push({ id, body });
        return goalContainer();
      },
      'POST /goal-containers': ({ body }: { body: GoalContainerInput }) => {
        made.push(body);
        return goalContainer({ id: 90 });
      },
    },
  };
}

describe('YearAdmin', () => {
  it('shows the year as the server keeps it', async () => {
    const server = serverWith([year(), pillar(2, 'Home')]);
    renderAdmin(goalsModule, 'year', { api: server.api });
    expect(await screen.findByRole('textbox', { name: /Word/ })).toHaveValue('Steady');
    expect(screen.getByRole('textbox', { name: /What the year is for/ })).toHaveValue(
      'A calm year.',
    );
    expect(screen.getByRole('textbox', { name: /Question we ask/ })).toHaveValue(
      'Does it help us?',
    );
  });

  it('lists each part under the one it sits in', async () => {
    const server = serverWith([
      year(),
      pillar(2, 'Home'),
      pillar(3, 'Body'),
      goalContainer({ id: 5, parentId: 2, name: 'Garden', depth: 3, sortOrder: 0 }),
    ]);
    renderAdmin(goalsModule, 'year', { api: server.api });
    const table = await screen.findByRole('table');
    const names = within(table)
      .getAllByRole('rowheader')
      .map((cell) => cell.textContent);
    expect(names).toEqual(['SteadyThe year', 'Home', 'Garden', 'Body']);
    expect(within(table).getAllByRole('button', { name: 'Take off' })).toHaveLength(3);
  });

  it('saves the year whole, with the dates it did not touch', async () => {
    const dated = goalContainer({
      id: 1,
      name: 'Steady',
      note: 'A calm year.',
      question: 'Does it help us?',
      depth: 1,
      sortOrder: 0,
      startOn: '2027-01-01',
      endOn: '2027-12-31',
    });
    const server = serverWith([dated, pillar(2, 'Home')]);
    renderAdmin(goalsModule, 'year', { api: server.api });
    const word = await screen.findByRole('textbox', { name: /Word/ });
    await userEvent.clear(word);
    await userEvent.type(word, 'Brave');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved')).toBeVisible();
    expect(server.patched).toEqual([
      {
        id: '1',
        body: {
          name: 'Brave',
          note: 'A calm year.',
          question: 'Does it help us?',
          startOn: '2027-01-01',
          endOn: '2027-12-31',
          sortOrder: 0,
        },
      },
    ]);
  });

  it.each([
    { inside: 'Nothing, on its own', sent: { name: 'Trips' } },
    { inside: 'Home', sent: { name: 'Trips', parentId: 2 } },
  ])('adds a part inside $inside', async ({ inside, sent }) => {
    const server = serverWith([
      year(),
      goalContainer({
        id: 2,
        parentId: 1,
        name: 'Home',
        sortOrder: 1,
        path: [goalContainerReference({ id: 2, name: 'Home' })],
      }),
    ]);
    renderAdmin(goalsModule, 'year', { api: server.api });
    await userEvent.click(await screen.findByRole('button', { name: 'Add a part' }));
    const dialog = await screen.findByRole('dialog', { name: 'Add a part' });
    await userEvent.type(within(dialog).getByRole('textbox', { name: /Name/ }), 'Trips');
    await userEvent.selectOptions(within(dialog).getByRole('combobox', { name: /Inside/ }), inside);
    await userEvent.click(within(dialog).getByRole('button', { name: 'Add' }));
    await waitFor(() => {
      expect(server.made).toEqual([sent]);
    });
  });

  it('does not send an empty word', async () => {
    const server = serverWith([year(), pillar(2, 'Home')]);
    renderAdmin(goalsModule, 'year', { api: server.api });
    await userEvent.clear(await screen.findByRole('textbox', { name: /Word/ }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Word is needed')).toBeVisible();
    expect(server.patched).toHaveLength(0);
    expect(screen.queryByText('Saved')).not.toBeInTheDocument();
  });

  it('says why a save was refused', async () => {
    const server = serverWith([year(), pillar(2, 'Home')], 'The question is too long.');
    renderAdmin(goalsModule, 'year', { api: server.api });
    await userEvent.type(await screen.findByRole('textbox', { name: /Word/ }), 's');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('The question is too long.')).toBeVisible();
    expect(screen.queryByText('Saved')).not.toBeInTheDocument();
  });
});
