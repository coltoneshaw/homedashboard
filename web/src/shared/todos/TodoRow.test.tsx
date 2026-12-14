import { screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import type { Todo } from '@/lib/wire';
import { QueryState } from '@/shared/ui/QueryState';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { todo, todoList, todoResult } from '@/test/wireFixtures';
import { TodoRow } from './TodoRow';
import { useTodos } from './useTodos';

/**
A list the way a screen shows one: rows from the query, so a tick shows once
the list has been asked for again.
*/
function List() {
  const todos = useTodos();
  return (
    <QueryState query={todos} variant="wall">
      {(list) =>
        list.items.map((item) => (
          <TodoRow key={`${item.source}-${item.id}`} todo={item} size="md" showCadence />
        ))
      }
    </QueryState>
  );
}

/**
A server holding one todo: ticking and un-ticking change what it lists.
*/
function serve(start: Todo) {
  const state = { item: start, calls: [] as string[] };
  const answer = (isDone: boolean) => (request: { url: URL }) => {
    state.calls.push(`${isDone ? 'PUT' : 'DELETE'} ${request.url.pathname}${request.url.search}`);
    state.item = { ...state.item, done: isDone };
    return json(todoResult({ todo: state.item, starsAdded: isDone ? 1 : -1 }));
  };
  stubApi({
    'GET /api/v1/todos': () => json(todoList({ items: [state.item] })),
    [`PUT /api/v1/todos/${start.source}/${start.id}/done`]: answer(true),
    [`DELETE /api/v1/todos/${start.source}/${start.id}/done`]: answer(false),
  });
  return state;
}

describe('TodoRow', () => {
  it('shows a todo as a row to tick, with its cadence', async () => {
    stubApi();
    renderUi(<TodoRow todo={todo()} size="md" showCadence />);
    expect(screen.getByRole('checkbox', { name: /Feed the dogs/ })).not.toBeChecked();
    expect(screen.getByText('Weekly')).toBeInTheDocument();
    // Read to me says whose it is, once the family has loaded.
    await waitFor(() => {
      expect(screen.getByRole('checkbox')).toHaveAttribute(
        'data-say',
        'Feed the dogs. For Philip.',
      );
    });
  });

  it('tags a monthly chore, and nothing that is not a chore', () => {
    stubApi();
    renderUi(
      <>
        <TodoRow
          todo={todo({ id: '30', title: 'Clean the fridge', cadence: 'monthly' })}
          size="md"
          showCadence
        />
        <TodoRow
          todo={{
            ...todo({ id: '5', source: 'task', title: 'Book the dentist' }),
            cadence: 'weekly',
          }}
          size="md"
        />
      </>,
    );
    expect(screen.getByText('Monthly')).toBeInTheDocument();
    expect(screen.queryByText('Weekly')).not.toBeInTheDocument();
  });

  it('names whose it is when asked, else shows its note', async () => {
    stubApi();
    renderUi(
      <>
        <TodoRow todo={todo()} size="sm" showPerson />
        <TodoRow
          todo={todo({ id: '5', title: 'Book the dentist', note: 'Due Friday' })}
          size="sm"
        />
      </>,
    );
    expect(await screen.findByText('Philip')).toBeInTheDocument();
    expect(screen.getByText('Due Friday')).toBeInTheDocument();
  });

  it('ticks through the API and shows the tick', async () => {
    const server = serve(todo());
    renderUi(<List />);
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    await waitFor(() => {
      expect(screen.getByRole('checkbox', { name: /Feed the dogs/ })).toBeChecked();
    });
    expect(server.calls).toEqual(['PUT /api/v1/todos/chore/11/done']);
  });

  it('un-ticks through the API', async () => {
    const server = serve(todo({ done: true }));
    renderUi(<List />);
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    await waitFor(() => {
      expect(screen.getByRole('checkbox', { name: /Feed the dogs/ })).not.toBeChecked();
    });
    expect(server.calls).toEqual(['DELETE /api/v1/todos/chore/11/done']);
  });

  it("shows the server's sentence when an un-tick is refused, and stays ticked", async () => {
    stubApi({
      'GET /api/v1/todos': () => json(todoList({ items: [todo({ done: true })] })),
      'DELETE /api/v1/todos/chore/11/done': () =>
        json(
          {
            title: 'Conflict',
            detail: 'The star from this job is already spent. Ask a parent to undo it.',
          },
          409,
        ),
    });
    renderUi(<List />);
    await userEvent.click(await screen.findByRole('checkbox', { name: /Feed the dogs/ }));
    expect(await screen.findByRole('alert')).toHaveTextContent(
      'The star from this job is already spent. Ask a parent to undo it.',
    );
    expect(screen.getByRole('checkbox', { name: /Feed the dogs/ })).toBeChecked();
  });
});
