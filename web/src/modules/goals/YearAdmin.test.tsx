import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { GoalContainerInput, GoalContainerPatch } from '@/lib/wire';
import { refuse, renderAdmin } from '@/test/renderUi';
import { goalContainer, goalContainerList } from '@/test/wireFixtures';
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
  const patched: { id: string; body: GoalContainerPatch }[] = [];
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
      'PATCH /goal-containers/{id}': ({
        path,
        body,
      }: {
        path: Record<string, string>;
        body: GoalContainerPatch;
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
    const server = serverWith([year(), pillar(2, 'Home'), pillar(3, 'Body'), pillar(4, 'Mind')]);
    renderAdmin(goalsModule, 'year', { api: server.api });
    expect(await screen.findByRole('textbox', { name: /The year’s word/ })).toHaveValue('Steady');
    expect(screen.getByRole('textbox', { name: /Guiding question/ })).toHaveValue(
      'Does it help us?',
    );
    expect(screen.getByRole('textbox', { name: /Second pillar/ })).toHaveValue('Body');
  });

  it('saves only what changed', async () => {
    const server = serverWith([year(), pillar(2, 'Home'), pillar(3, 'Body'), pillar(4, 'Mind')]);
    renderAdmin(goalsModule, 'year', { api: server.api });
    const word = await screen.findByRole('textbox', { name: /The year’s word/ });
    await userEvent.clear(word);
    await userEvent.type(word, 'Brave');
    await userEvent.clear(screen.getByRole('textbox', { name: /Third pillar/ }));
    await userEvent.type(screen.getByRole('textbox', { name: /Third pillar/ }), 'Family');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved')).toBeVisible();
    expect(server.patched).toEqual([
      { id: '1', body: { name: 'Brave', note: 'A calm year.', question: 'Does it help us?' } },
      { id: '4', body: { name: 'Family' } },
    ]);
  });

  it('makes the pillars that are missing under the year', async () => {
    const server = serverWith([year(), pillar(2, 'Home')]);
    renderAdmin(goalsModule, 'year', { api: server.api });
    await userEvent.type(await screen.findByRole('textbox', { name: /Second pillar/ }), 'Body');
    await userEvent.type(screen.getByRole('textbox', { name: /Third pillar/ }), 'Mind');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('Saved')).toBeVisible();
    expect(server.made).toEqual([
      { parentId: 1, name: 'Body', sortOrder: 1 },
      { parentId: 1, name: 'Mind', sortOrder: 2 },
    ]);
  });

  it.each([
    { name: 'a word left empty', clear: /The year’s word/, shown: 'The year’s word is needed' },
    { name: 'a pillar left empty', clear: /First pillar/, shown: 'First pillar is needed' },
  ])('does not send $name', async ({ clear, shown }) => {
    const server = serverWith([year(), pillar(2, 'Home'), pillar(3, 'Body'), pillar(4, 'Mind')]);
    renderAdmin(goalsModule, 'year', { api: server.api });
    await userEvent.clear(await screen.findByRole('textbox', { name: clear }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText(shown)).toBeVisible();
    expect(server.patched).toHaveLength(0);
    expect(screen.queryByText('Saved')).not.toBeInTheDocument();
  });

  it('says why a save was refused', async () => {
    const server = serverWith(
      [year(), pillar(2, 'Home'), pillar(3, 'Body'), pillar(4, 'Mind')],
      'The question is too long.',
    );
    renderAdmin(goalsModule, 'year', { api: server.api });
    const word = await screen.findByRole('textbox', { name: /The year’s word/ });
    await userEvent.type(word, 's');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(await screen.findByText('The question is too long.')).toBeVisible();
    expect(screen.queryByText('Saved')).not.toBeInTheDocument();
  });
});
