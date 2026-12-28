import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MOST_SAID, ReadingContext } from '../base/readingContext';
import { MealCard } from './MealCard';

const meal = {
  title: 'Pasta bake',
  photo: '/pasta.png',
  note: '45 minutes',
  sides: ['salad'],
  toBuy: { count: 1, firstName: 'buns' },
  cook: { name: 'Jo', color: 'pink' },
  serveTime: '18:30',
  prep: [{ note: 'Start', atTime: '09:00', isDone: false }],
};

/*
How big a card draws is the width of its box (CSS container queries, which
jsdom has no layout for), so every size is the same parts: a card has to show
all of them, and a card with no dinner none of the picture.
*/
describe('MealCard', () => {
  it.each([
    { name: 'a planned day', isToday: false, day: 'Wed 23 · 6:30 PM', title: 'Pasta bake' },
    { name: 'tonight', isToday: true, day: 'Tonight · 6:30 PM', title: 'Pasta bake' },
  ])(
    '$name keeps its picture, day and time, name, sides, note, face and tag',
    ({ isToday, day, title }) => {
      renderUi(
        <MealCard
          day="Wed 23"
          isToday={isToday}
          meal={meal}
          onOpen={() => undefined}
          onPrepToggle={() => undefined}
        />,
      );
      expect(screen.getByRole('img', { name: title })).toBeVisible();
      expect(screen.getByText(day)).toBeVisible();
      expect(screen.getByRole('heading', { name: title })).toBeVisible();
      expect(screen.getByText('with salad')).toBeVisible();
      expect(screen.getByText('45 minutes')).toBeVisible();
      expect(screen.getByText('Jo cooks')).toBeVisible();
      expect(screen.getByText('Start by 9:00 AM')).toBeVisible();
      expect(screen.getByText('Buy buns')).toBeVisible();
    },
  );

  it.each([
    { name: 'with a photo', photo: '/pasta.png', picture: 'Pasta bake' },
    { name: 'without one', photo: undefined, picture: 'Pasta bake, no picture yet' },
  ])('a picture is drawn $name', ({ photo, picture }) => {
    renderUi(<MealCard day="Wed 23" meal={{ title: 'Pasta bake', ...(photo && { photo }) }} />);
    expect(screen.getByRole('img', { name: picture })).toBeVisible();
  });

  it.each([
    {
      name: 'with things to do and Change',
      extra: { toBuy: meal.toBuy, prep: meal.prep },
      canChange: true,
    },
    { name: 'with nothing to do', extra: {}, canChange: false },
  ])('$name, who cooks is the last line with Change at its end', ({ extra, canChange }) => {
    renderUi(
      <MealCard
        day="Wed 23"
        meal={{ title: 'Pasta bake', cook: meal.cook, serveTime: meal.serveTime, ...extra }}
        {...(canChange && { onChange: vi.fn() })}
      />,
    );
    const cook = screen.getByText('Jo cooks');
    const card = cook.closest('[data-tile]') ?? document.body;
    const words = [...card.querySelectorAll('p, span, button')].filter(
      (part) => part.children.length === 0,
    );
    expect(words.at(-1)).toHaveTextContent(canChange ? 'Change' : 'Jo cooks');
    expect(words.at(canChange ? -2 : -1)).toBe(cook);
  });

  it('stacks what is to be done right over Change, never beside it', () => {
    renderUi(<MealCard day="Wed 23" meal={meal} onChange={vi.fn()} onPrepToggle={vi.fn()} />);
    const change = screen.getByRole('button', { name: 'Change' });
    const buy = screen.getByText('Buy buns');
    const step = screen.getByRole('checkbox', { name: /Start/ });
    // One mark to a row, the last just before the line Change is on.
    expect(buy.parentElement).toHaveAttribute('data-stacked');
    expect(step.parentElement).toBe(buy.parentElement);
    expect(buy.parentElement?.nextElementSibling).toContainElement(change);
    expect(change.parentElement).toHaveTextContent(/Jo cooksChange$/);
  });

  it('clamps a long name to three lines and keeps the full name for assistive tech', () => {
    const title =
      'Slow-roasted pulled pork shoulder with coleslaw, pickles and soft rolls for everyone';
    renderUi(<MealCard day="Wed 23" meal={{ title }} />);
    const heading = screen.getByRole('heading', { name: title });
    expect(heading).toHaveTextContent(title);
    expect(heading).toHaveAttribute('data-line-clamp', 'true');
    expect(heading).toHaveAttribute('data-whole-on-tap', 'true');
    expect(heading.getAttribute('style')).toContain('--title-line-clamp: 3');
  });

  it('opens the meal from its name', async () => {
    const onOpen = vi.fn();
    renderUi(<MealCard day="Wed 23" meal={meal} onOpen={onOpen} />);
    await userEvent.click(screen.getByRole('button', { name: 'Open Pasta bake' }));
    expect(onOpen).toHaveBeenCalled();
  });

  it('a day with nothing planned is a plain outline, offers a pick and has no picture', async () => {
    const onPick = vi.fn();
    renderUi(<MealCard day="Sun 27" onPick={onPick} />);
    expect(screen.getByText('Not planned yet')).toBeVisible();
    expect(screen.queryByRole('img')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Pick a dinner' }));
    expect(onPick).toHaveBeenCalled();
  });

  it('a day gone by with nothing planned says so in words and offers nothing', () => {
    renderUi(<MealCard day="Wed 23" isPast />);
    expect(screen.getByText('Nothing was planned')).toBeVisible();
    expect(screen.queryByText('Not planned yet')).toBeNull();
    expect(screen.queryByRole('button')).toBeNull();
  });
});

describe('MealCard in reading mode', () => {
  it.each([
    {
      name: 'a planned day',
      card: { day: 'Tue 22', meal, says: 'On Tuesday, dinner is Pasta bake.' },
      speaker: 'Read aloud: Tue 22: Pasta bake',
    },
    {
      name: 'a day with nothing planned',
      card: { day: 'Sat 26', says: 'Saturday: nothing is planned yet.' },
      speaker: 'Read aloud: Sat 26: nothing planned',
    },
  ])('puts one speaker on $name and reads its sentence', async ({ card, speaker }) => {
    const read = vi.fn();
    renderUi(
      <ReadingContext value={{ isOn: true, current: undefined, read }}>
        <MealCard {...card} {...(card.meal ? { onOpen: vi.fn() } : {})} />
      </ReadingContext>,
    );
    await userEvent.click(screen.getByRole('button', { name: speaker }));
    expect(read).toHaveBeenCalledExactlyOnceWith(card.says);
    expect(card.says.length).toBeLessThanOrEqual(MOST_SAID);
  });

  it('has no speaker with Read off', () => {
    renderUi(<MealCard day="Tue 22" meal={meal} says="On Tuesday, dinner is Pasta bake." />);
    expect(screen.queryByRole('button', { name: /^Read aloud/ })).not.toBeInTheDocument();
  });
});
