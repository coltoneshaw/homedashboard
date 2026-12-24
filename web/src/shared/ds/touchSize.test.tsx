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

  // jsdom draws no CSS, so the rule itself is read from the files the classes come from.
  it.each([
    'internal/press.module.css',
    'meals/AheadPill.module.css',
    'meals/DinnerMarks.module.css',
  ])('%s sets a minimum height of the wall touch size', (file) => {
    const css = readFileSync(new URL(file, import.meta.url), 'utf8');
    expect(css).toContain('min-height: var(--wall-touch)');
  });
});
