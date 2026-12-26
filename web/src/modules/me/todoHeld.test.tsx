import type { QueryClient } from '@tanstack/react-query';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { newQueryClient } from '@/lib/queryClient';
import { BoardPage, defineModule } from '@/shared/board';
import { renderModule } from '@/test/renderUi';
import { person, personList, todo, todoList } from '@/test/wireFixtures';
import { meModule } from './module';
import { personWidget } from './widgets';

const SAM = 21;

const host = defineModule({
  id: 'cards',
  name: 'Cards',
  routes: [
    {
      path: '/card',
      Component: () => (
        <BoardPage
          board="cards"
          title="Cards"
          defaults={[
            {
              id: `me.person:${String(SAM)}`,
              widget: 'me.person',
              size: '2x1',
              settings: { personId: SAM },
            },
          ]}
        />
      ),
    },
  ],
});

function server(asked: string[]) {
  return {
    'GET /people': () =>
      personList({
        people: [person({ id: SAM, name: 'Sam', initial: 'S', color: '#9be7b8', role: 'kid' })],
      }),
    'GET /todos': ({ query }: { query: URLSearchParams }) => {
      asked.push(query.get('personId') ?? 'all');
      return todoList({
        items: [todo({ source: 'chore', id: '1', title: 'Water the ferns', personId: SAM })],
      });
    },
  };
}

describe("a person's to-dos", () => {
  it('are read ahead by the shell, once per person', async () => {
    const asked: string[] = [];
    const client: QueryClient = newQueryClient();
    renderModule(host, {
      at: '/nowhere',
      beside: [meModule],
      who: 'wall',
      api: server(asked),
      client,
    });
    const reads = personWidget.readsFor(
      { id: 'me.person:21', widget: 'me.person', size: '2x1', settings: { personId: SAM } },
      {} as never,
    );
    expect(reads).toHaveLength(1);
    await reads[0]?.fetch(client);
    expect(asked).toEqual([String(SAM)]);
    expect(client.getQueryData(reads[0]?.queryKey ?? [])).toBeDefined();
  });

  it('draw at once from what is held, with no loading state and no second ask until stale', async () => {
    const asked: string[] = [];
    const client = newQueryClient();
    const [read] = personWidget.readsFor(
      { id: 'me.person:21', widget: 'me.person', size: '2x1', settings: { personId: SAM } },
      {} as never,
    );
    renderModule(host, {
      at: '/card',
      beside: [meModule],
      who: 'wall',
      api: server(asked),
      client,
    });
    await read?.fetch(client);
    expect(await screen.findByRole('checkbox', { name: /Water the ferns/ })).toBeVisible();
    expect(screen.queryByText('Loading')).not.toBeInTheDocument();
    expect(asked).toEqual([String(SAM)]);
  });
});
