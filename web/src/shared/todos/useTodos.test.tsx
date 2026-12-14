import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { QueryState } from '@/shared/ui/QueryState';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { todoList } from '@/test/wireFixtures';
import { useTodos } from './useTodos';

interface ListProperties {
  personId?: number;
  date?: string;
  source?: 'chore' | 'task';
}

function List({ personId, date, source }: ListProperties) {
  const todos = useTodos({ personId, date, source });
  return (
    <QueryState query={todos} variant="wall">
      {(list) => (
        <p>
          {list.date}: {list.items.map((item) => item.title).join(', ')}
        </p>
      )}
    </QueryState>
  );
}

describe('useTodos', () => {
  it("gives today's list, in the server's order, with no filter in the address", async () => {
    const searches: string[] = [];
    stubApi({
      'GET /api/v1/todos': ({ url }) => {
        searches.push(url.search);
        return json(todoList());
      },
    });
    renderUi(<List />);
    expect(
      await screen.findByText(
        '2026-12-14: Feed the dogs, Make my bed, Help fold the laundry, Book the dentist',
      ),
    ).toBeInTheDocument();
    expect(searches).toEqual(['']);
  });

  it('passes its filters to the server', async () => {
    const searches: string[] = [];
    stubApi({
      'GET /api/v1/todos': ({ url }) => {
        searches.push(url.search);
        return json(todoList({ date: '2026-12-15', items: [] }));
      },
    });
    renderUi(<List personId={3} date="2026-12-15" source="chore" />);
    expect(await screen.findByText(/2026-12-15:/)).toBeInTheDocument();
    expect(searches).toEqual(['?date=2026-12-15&personId=3&source=chore']);
  });

  it('reports a failure', async () => {
    stubApi({ 'GET /api/v1/todos': () => json({ detail: 'Database is down' }, 500) });
    renderUi(<List />);
    expect(await screen.findByRole('alert')).toHaveTextContent('Database is down');
  });
});
