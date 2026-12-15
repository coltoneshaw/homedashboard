import { createSampleStore } from '@/lib/sampleStore';
import { sampleCards, sampleDone } from './cardFixtures';

interface Todo {
  id: string;
  title: string;
  isDone: boolean;
}

type Todos = Readonly<Record<number, readonly Todo[]>>;

const store = createSampleStore<Todos>(
  Object.fromEntries(
    sampleCards.map((card) => [
      card.id,
      card.todos.map((todo) => ({ ...todo, isDone: sampleDone[todo.id] ?? false })),
    ]),
  ),
);

/**
What each person has to do today, shared by their card on a board and their
own dashboard until the Today endpoint exists.
*/
export function useTodos() {
  const todos = store.useValue();
  return {
    todos,
    toggle: (id: string, isDone: boolean) => {
      store.change((previous) =>
        Object.fromEntries(
          Object.entries(previous).map(([personId, list]) => [
            personId,
            list.map((todo) => (todo.id === id ? { ...todo, isDone } : todo)),
          ]),
        ),
      );
    },
    add: (personId: number, title: string) => {
      store.change((previous) => {
        const mine = previous[personId] ?? [];
        return {
          ...previous,
          [personId]: [...mine, { id: `quick-${personId}-${mine.length}`, title, isDone: false }],
        };
      });
    },
  };
}

/**
How many things each person still has to do today, for their face in the dock.
*/
export function useTodosLeft(): Readonly<Record<number, number>> {
  const { todos } = useTodos();
  return Object.fromEntries(
    Object.entries(todos).map(([personId, list]) => [
      personId,
      list.filter((todo) => !todo.isDone).length,
    ]),
  );
}
