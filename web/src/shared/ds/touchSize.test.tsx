import { readFileSync } from 'node:fs';
import path from 'node:path';
import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { IconPencil } from '@tabler/icons-react';
import { Menu } from '@mantine/core';
import { renderUi } from '@/test/renderUi';
import { arrangePx, touchCoarsePx, touchPx } from './theme/tokens';
import { Callout } from './base/Callout';
import { Expander } from './base/Expander';
import { IconButton } from './base/IconButton';
import { ListRow } from './lists/ListRow';
import { AheadPill } from './meals/AheadPill';
import { DinnerMarks } from './meals/DinnerMarks';
import { MealWeek } from './meals/MealWeek';
import { PageBar } from './layout/PageBar';

const noop = () => undefined;

// The tests run from `web/`; jsdom draws no CSS, so a rule is read from the file its class comes from.
const source = (file: string) =>
  readFileSync(path.join(process.cwd(), 'src/shared/ds', file), 'utf8');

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
  {
    name: 'an item in a menu',
    ui: (
      <Menu defaultOpened>
        <Menu.Target>
          <span>Board</span>
        </Menu.Target>
        <Menu.Dropdown>
          <Menu.Item onClick={noop}>Arrange</Menu.Item>
        </Menu.Dropdown>
      </Menu>
    ),
    find: () => screen.getByRole('menuitem', { name: 'Arrange' }),
    mark: /menuItem/,
  },
];

describe('touch size', () => {
  it.each(pressables)('$name carries its touch-size class', ({ ui, find, mark }) => {
    renderUi(ui);
    expect(find()).toHaveClass(mark);
  });

  // A touch-sized icon button is a finger wide whatever its kind: a soft one
  // brings its own colors, and they must not drop the size.
  it.each(['quiet', 'soft', 'ghost'] as const)('a touch-sized %s icon button', (kind) => {
    renderUi(<IconButton kind={kind} label="Edit" icon={IconPencil} isTouchSized />);
    expect(screen.getByRole('button', { name: 'Edit' }).getAttribute('style')).toContain(
      '--ai-size: var(--wall-touch)',
    );
  });

  // A locked part is not pressable, so it is given no press area.
  it.each([
    {
      name: 'a locked step',
      ui: (
        <DinnerMarks prep={[{ note: 'Thaw', isDone: false, isLocked: true }]} onPrepToggle={noop} />
      ),
    },
    {
      name: 'a locked pill',
      ui: <AheadPill note="Buy buns" isDone={false} isLocked onToggle={noop} />,
    },
  ])('$name has no press class and is no checkbox', ({ ui }) => {
    const { container } = renderUi(ui);
    expect(screen.queryByRole('checkbox')).toBeNull();
    expect(
      container.querySelector('[class*="press"], [class*="hit"], [class*="step"], [class*="pill"]'),
    ).toBeNull();
    expect(screen.getByLabelText('Locked')).toBeInTheDocument();
  });

  // jsdom draws no CSS, so the rules themselves are read from the files the classes come from.
  it('presses at touch size under a coarse pointer and on a wall, a mouse size otherwise', () => {
    const css = source('internal/press.module.css');
    expect(css).toContain('--press: var(--wall-press);');
    expect(css).toMatch(/@media \(pointer: coarse\) \{[^}]*\{[^}]*--press: var\(--wall-touch\);/);
    expect(css).toContain(':global(:root[data-wall]) :is(.press, .tall, .hit)');
    expect(css).toContain('min-height: var(--press);');
  });

  it('gives a touch screen at least the coarse touch size, and a mouse the token as it grows', () => {
    const css = source('theme/wallSurface.css');
    expect(css).toMatch(
      new RegExp(
        String.raw`@media \(pointer: coarse\) \{\s*:root:root \{\s*--wall-touch: max\(${String(touchPx / 16)}rem, ${String(touchCoarsePx)}px\);`,
      ),
    );
  });

  it('a float is pressed across at least a touch target, and floats in a row are given the gap that keeps their hit areas apart', () => {
    // Both are rem, so the wall's larger root size grows them together.
    expect(arrangePx.hit).toBeGreaterThanOrEqual(touchPx);
    expect(arrangePx.hit).toBeGreaterThan(arrangePx.drawn);
    const css = source('base/IconButton.module.css');
    expect(css).toMatch(
      /\.float::before \{[^}]*inset: calc\(\(var\(--float-hit\) - var\(--float-drawn\)\) \/ -2\);/,
    );
    expect(source('theme/wallVariables.ts')).toContain(
      "'--wall-float-apart': rem(arrangePx.hit - arrangePx.drawn)",
    );
  });

  it('a dock tab is at least a touch target both ways, so Today and More are 44 on a phone', () => {
    const css = source('layout/Dock.module.css');
    expect(css).toMatch(/\.item \{[^}]*min-height: var\(--wall-touch\);/);
    expect(css).toMatch(/\.item \{[^}]*min-width: max\([^;]*var\(--wall-touch\)\);/);
  });

  it('a Callout is a step larger under a coarse pointer and on a wall, compact under a mouse', () => {
    renderUi(
      <Callout kind="info" title="Heard nothing">
        Try again
      </Callout>,
    );
    expect(screen.getByRole('status')).toHaveClass(/root/);
    const css = source('base/Callout.module.css');
    expect(css).toMatch(
      /@media \(pointer: coarse\) \{[\s\S]*\.title,\s*\.message \{\s*font-size: var\(--mantine-font-size-md\);/,
    );
    expect(css).toContain(':global(:root[data-wall]) :is(.title, .message)');
  });

  it('a menu item is a finger tall under a coarse pointer and on a wall, compact with a mouse', () => {
    const css = source('theme/components/Touch.module.css');
    expect(css).toMatch(
      /@media \(pointer: coarse\) \{\s*\.menuItem \{\s*min-height: var\(--wall-touch\);/,
    );
    expect(css).toMatch(
      /:global\(:root\[data-wall\]\) \.menuItem \{\s*min-height: var\(--wall-touch\);/,
    );
    // With a mouse no rule applies: the item keeps Mantine's compact size.
    expect(css).not.toMatch(/^\.menuItem \{/m);
  });

  it('a pill opens its overflow, or its Badge clips the hit area it grows', () => {
    expect(source('meals/AheadPill.module.css')).toMatch(/\.pill \{[^}]*overflow: visible;/);
  });

  it.each(['meals/AheadPill.module.css', 'meals/DinnerMarks.module.css'])(
    '%s takes its size from the press classes',
    (file) => {
      const css = source(file);
      expect(css).toContain('composes: ');
      expect(css).toContain('internal/press.module.css');
    },
  );
});
