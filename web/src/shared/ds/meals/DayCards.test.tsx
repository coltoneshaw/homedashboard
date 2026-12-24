import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  fitLayout as layout,
  fitRow as row,
  fitLine as line,
  fitGap as gap,
} from '@/test/fitLayout';
import { renderUi } from '@/test/renderUi';
import { DayCards } from './DayCards';
import { MealCard } from './MealCard';

afterEach(() => {
  vi.restoreAllMocks();
});

const week = ['Mon 21', 'Tue 22', 'Wed 23', 'Thu 24', 'Fri 25', 'Sat 26', 'Sun 27'];

function drawn() {
  const list = screen.getByRole('list', { name: "The week's dinners" });
  return within(list)
    .getAllByRole('listitem')
    .map((item) => within(item).getByText(/^\w{3} \d\d/).textContent);
}

function Week({ keep, onMore }: { keep: number; onMore: () => void }) {
  return (
    <DayCards label="The week's dinners" keep={keep} onMore={onMore}>
      {week.map((day) => (
        <MealCard key={day} day={day} />
      ))}
    </DayCards>
  );
}

// Cards two across, 40 tall a row in the layout jsdom is given.
const rows = (count: number) => count * row + gap + line;

describe('the week in a tile of fixed height', () => {
  it.each([
    { name: 'today early in the week', keep: 0, room: rows(1), shown: ['Mon 21', 'Tue 22'] },
    { name: 'today mid-week', keep: 2, room: rows(1), shown: ['Wed 23', 'Thu 24'] },
    {
      name: 'today mid-week, two rows',
      keep: 2,
      room: rows(2),
      shown: ['Wed 23', 'Thu 24', 'Fri 25', 'Sat 26'],
    },
    // The week ends first: the cards start earlier, so today is still drawn.
    { name: 'today the last day', keep: 6, room: rows(1), shown: ['Sat 26', 'Sun 27'] },
  ])('draws whole cards and never leaves out today: $name', ({ keep, room, shown }) => {
    layout(room, { across: 2 });
    renderUi(<Week keep={keep} onMore={() => undefined} />);
    expect(drawn()).toEqual(shown);
    expect(screen.getByText(`+${String(week.length - shown.length)} more`)).toBeVisible();
  });

  it('draws every card when they all fit, with no line', () => {
    layout(400, { across: 2 });
    renderUi(<Week keep={2} onMore={() => undefined} />);
    expect(drawn()).toEqual(week);
    expect(screen.queryByText(/more$/)).toBeNull();
  });

  // jsdom cannot grow the tile: the floor the cards ask it for is what shows
  // they are all drawn where it grows (seven cards two across, four rows).
  it('asks a tile that grows for every card', () => {
    layout(0, { across: 2, canGrow: true });
    renderUi(<Week keep={2} onMore={() => undefined} />);
    expect(screen.getByRole('list', { name: "The week's dinners" }).style.minHeight).toBe(
      `${String(4 * row)}px`,
    );
  });

  it('"+N more" is a button that opens the whole week', async () => {
    layout(rows(1), { across: 2 });
    const onMore = vi.fn();
    renderUi(<Week keep={2} onMore={onMore} />);
    await userEvent.click(screen.getByRole('button', { name: 'Show all 7 dinners' }));
    expect(onMore).toHaveBeenCalledOnce();
  });

  it.each([
    { name: 'a step still to do', isDone: false, mark: 'Start by 9:00 AM' },
    { name: 'a step done', isDone: true, mark: 'Start by 9:00 AM' },
  ])('a drawn day keeps its prep mark: $name', ({ isDone, mark }) => {
    layout(rows(1), { across: 2 });
    renderUi(
      <DayCards label="The week's dinners" keep={0} onMore={() => undefined}>
        {week.map((day) => (
          <MealCard
            key={day}
            day={day}
            meal={{ title: 'Pasta bake', prep: [{ note: 'Start', atTime: '09:00', isDone }] }}
            onPrepToggle={() => undefined}
          />
        ))}
      </DayCards>,
    );
    const first = within(screen.getByRole('list', { name: "The week's dinners" })).getAllByRole(
      'listitem',
    )[0];
    expect(first && within(first).getByText(mark)).toBeVisible();
  });
});
