import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MOST_SAID, ReadingContext } from '../base/readingContext';
import { PersonCard } from './PersonCard';

const todos = [
  { id: 'a', title: 'Feed the dogs', isDone: false },
  { id: 'b', title: 'Make my bed', isDone: true },
  { id: 'c', title: 'Read for twenty minutes', isDone: false },
];

function draw(left?: number, rows = todos) {
  const read = vi.fn();
  renderUi(
    <ReadingContext value={{ isOn: true, current: undefined, read }}>
      <PersonCard
        name="Fi"
        color="blue"
        todos={rows}
        onToggle={vi.fn()}
        {...(left === undefined ? {} : { left })}
      />
    </ReadingContext>,
  );
  return read;
}

describe('a person card in reading mode', () => {
  it.each([
    { name: 'some left', left: undefined, rows: todos, says: 'Fi has two things left today.' },
    { name: 'one left', left: 1, rows: todos, says: 'Fi has one thing left today.' },
    { name: 'none left', left: 0, rows: [], says: 'Fi is all done.' },
  ])('says, with $name: $says', async ({ left, rows, says }) => {
    const read = draw(left, rows);
    await userEvent.click(screen.getByRole('button', { name: 'Read Fi' }));
    expect(read).toHaveBeenCalledExactlyOnceWith(says);
    expect(says.length).toBeLessThanOrEqual(MOST_SAID);
  });

  it.each([
    { title: 'Feed the dogs', says: 'Feed the dogs. Not done yet.' },
    { title: 'Make my bed', says: 'Make my bed. Done.' },
  ])('reads a row on its own: $says', async ({ title, says }) => {
    const read = draw();
    await userEvent.click(screen.getByRole('button', { name: `Read ${title}` }));
    expect(read).toHaveBeenCalledExactlyOnceWith(says);
  });
});
