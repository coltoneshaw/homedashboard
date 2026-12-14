import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { todo, todoResult } from '@/test/wireFixtures';
import { useToggleTodo } from './useToggleTodo';

interface TickProperties {
  date?: string;
  source?: 'chore' | 'goal';
}

function Tick({ date, source = 'chore' }: TickProperties) {
  const toggle = useToggleTodo({ date });
  return (
    <button
      type="button"
      onClick={() => {
        toggle.mutate({ todo: todo({ source, id: '11' }), done: true });
      }}
    >
      {toggle.isSuccess ? `Bank: ${toggle.data.starBalance}` : 'Tick'}
    </button>
  );
}

describe('useToggleTodo', () => {
  it('ticks for another day when a parent gives the date', async () => {
    const searches: string[] = [];
    stubApi({
      'PUT /api/v1/todos/chore/11/done': ({ url }) => {
        searches.push(url.search);
        return json(todoResult());
      },
    });
    renderUi(<Tick date="2026-12-12" />);
    await userEvent.click(screen.getByRole('button', { name: 'Tick' }));
    expect(await screen.findByRole('button', { name: 'Bank: 13' })).toBeInTheDocument();
    expect(searches).toEqual(['?date=2026-12-12']);
  });

  it("asks again for the todos, the stars, the todo's own area and every assembled screen", async () => {
    stubApi({ 'PUT /api/v1/todos/goal/11/done': () => json(todoResult()) });
    const { client } = renderUi(<Tick source="goal" />);
    const invalidate = vi.spyOn(client, 'invalidateQueries');
    await userEvent.click(screen.getByRole('button', { name: 'Tick' }));
    await waitFor(() => {
      expect(invalidate.mock.calls.map(([filters]) => filters?.queryKey?.[0])).toEqual([
        'todos',
        'stars',
        'goals',
        'today',
        'dashboard',
        'reset',
        'people',
      ]);
    });
  });
});
