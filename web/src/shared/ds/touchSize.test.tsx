import { readFileSync } from 'node:fs';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Expander } from './base/Expander';
import { ListRow } from './lists/ListRow';
import { AheadPill } from './meals/AheadPill';
import { DinnerMarks } from './meals/DinnerMarks';
import { MealWeek } from './meals/MealWeek';
import { PageBar } from './layout/PageBar';

const noop = () => undefined;

// What a finger can press at the wall is `--wall-touch` tall: the part carries the class that says so.
const pressables = [
  {
    name: 'a list row that opens something',
    ui: <ListRow name="Holiday" onOpen={noop} />,
    find: () => screen.getByRole('button', { name: 'Open Holiday' }),
    mark: /press/,
  },
  {
    name: 'the link on a page trail',
    ui: <PageBar title="Our year" crumbs={[{ label: 'Goals', onOpen: noop }]} />,
    find: () => screen.getByRole('button', { name: 'Goals' }),
    mark: /hit/,
  },
  {
    name: 'a folding heading',
    ui: (
      <Expander label="Calendars">
        <p>Family</p>
      </Expander>
    ),
    find: () => screen.getByRole('button', { name: 'Calendars' }),
    mark: /press/,
  },
  {
    name: 'the plan button on a week of dinners',
    ui: <MealWeek days={[{ date: '2026-12-14', weekday: 'Mon' }]} onPlan={noop} />,
    find: () => screen.getByRole('button', { name: 'Plan meals' }),
    mark: /tall/,
  },
  {
    name: 'a step to do ahead',
    ui: <DinnerMarks prep={[{ note: 'Thaw', isDone: false }]} onPrepToggle={noop} />,
    find: () => screen.getByRole('checkbox', { name: 'Thaw' }),
    mark: /step/,
  },
  {
    name: 'a pill to do ahead',
    ui: <AheadPill note="Buy buns" isDone={false} onToggle={noop} />,
    find: () => screen.getByRole('checkbox', { name: 'Buy buns' }),
    mark: /pill/,
  },
];

describe('touch size', () => {
  it.each(pressables)('$name carries its touch-size class', ({ ui, find, mark }) => {
    renderUi(ui);
    expect(find()).toHaveClass(mark);
  });

  // jsdom draws no CSS, so the rules themselves are read from the files the classes come from.
  it('presses at touch size under a coarse pointer and on a wall, a mouse size otherwise', () => {
    const css = readFileSync(new URL('internal/press.module.css', import.meta.url), 'utf8');
    expect(css).toContain('--press: var(--wall-press);');
    expect(css).toMatch(/@media \(pointer: coarse\) \{[^}]*\{[^}]*--press: var\(--wall-touch\);/);
    expect(css).toContain(':global(:root[data-wall]) :is(.press, .tall, .hit)');
    expect(css).toContain('min-height: var(--press);');
  });

  it.each(['meals/AheadPill.module.css', 'meals/DinnerMarks.module.css'])(
    '%s takes its size from the press classes',
    (file) => {
      const css = readFileSync(new URL(file, import.meta.url), 'utf8');
      expect(css).toContain('composes: ');
      expect(css).toContain('internal/press.module.css');
    },
  );
});
