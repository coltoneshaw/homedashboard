import { screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { PersonCard } from '../people/PersonCard';
import { TaskListBlock } from './TaskListBlock';

/*
jsdom has no layout. Every box is `box` tall and the nth child of a box is 40
tall, sitting under the ones before it, and the "+N more" line is 24 tall.
*/
const row = 40;
const line = 24;

function layout(box: number) {
  vi.spyOn(HTMLElement.prototype, 'clientHeight', 'get').mockReturnValue(box);
  vi.spyOn(HTMLElement.prototype, 'getBoundingClientRect').mockImplementation(function (
    this: HTMLElement,
  ) {
    const place = this.parentElement ? [...this.parentElement.children].indexOf(this) : -1;
    const height = this.dataset['more'] === undefined ? row : line;
    return { top: 0, bottom: place < 0 ? box : place * row + height, height } as DOMRect;
  });
}

afterEach(() => {
  vi.restoreAllMocks();
});

const names = ['Bins', 'Dishes', 'Laundry', 'Dogs'];
const todos = names.map((name) => ({ id: name, title: name, isDone: false }));

const sizes = [
  { box: 0, shown: names, more: null },
  { box: 400, shown: names, more: null },
  { box: 320, shown: names, more: null },
  { box: 247, shown: names, more: null },
  { box: 200, shown: names, more: null },
  { box: 160, shown: names, more: null },
  { box: 144, shown: ['Bins', 'Dishes', 'Laundry'], more: '+1 more' },
  { box: 130, shown: ['Bins', 'Dishes'], more: '+2 more' },
  { box: 120, shown: ['Bins', 'Dishes'], more: '+2 more' },
  { box: 64, shown: ['Bins'], more: '+3 more' },
  { box: 40, shown: ['Bins'], more: '+3 more' },
];

function expectRows(shown: string[], more: string | null) {
  for (const name of names) {
    const label = screen.queryByText(name);
    if (shown.includes(name)) expect(label).toBeVisible();
    else expect(label).toBeNull();
  }
  if (more) expect(screen.getByText(more)).toBeVisible();
  else expect(screen.queryByText(/more$/)).toBeNull();
}

describe('lists on Today that fit their tile', () => {
  it.each(sizes)('Up for grabs in $box shows $shown and $more', ({ box, shown, more }) => {
    layout(box);
    renderUi(
      <TaskListBlock
        kind="grabs"
        tasks={todos.map((todo) => ({ ...todo, stars: 1 }))}
        onToggle={vi.fn()}
      />,
    );
    expectRows(shown, more);
  });

  it.each(sizes)('a person card in $box shows $shown and $more', ({ box, shown, more }) => {
    layout(box);
    renderUi(<PersonCard name="Fi" color="green" todos={todos} onToggle={vi.fn()} />);
    expectRows(shown, more);
  });
});

describe('a person card with a goal', () => {
  const drawing = <p>Goal drawing</p>;
  // Where every job fits the goal stays whole. Where one does not, the drawing and the
  // goal's line go before a job is left out (jsdom cannot say how much room they gave back).
  it.each([
    { box: 400, drawing: true, goal: true, jobs: ['Bins', 'Dishes', 'Laundry', 'Dogs'] },
    { box: 120, drawing: false, goal: false, jobs: ['Bins', 'Dishes'] },
    { box: 64, drawing: false, goal: false, jobs: ['Bins'] },
  ])(
    'in $box keeps the drawing: $drawing and the line: $goal',
    ({ box, drawing: hasDrawing, goal, jobs }) => {
      layout(box);
      renderUi(
        <PersonCard
          name="Fi"
          color="green"
          todos={todos}
          onToggle={vi.fn()}
          goal="Read 20 books"
          goalDrawing={drawing}
        />,
      );
      expect(screen.queryByText('Goal drawing') !== null).toBe(hasDrawing);
      expect(screen.queryByText('Read 20 books') !== null).toBe(goal);
      for (const job of names) expect(screen.queryByText(job) !== null).toBe(jobs.includes(job));
    },
  );
});
