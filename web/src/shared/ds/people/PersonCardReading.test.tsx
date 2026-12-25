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

function draw() {
  const read = vi.fn();
  renderUi(
    <ReadingContext value={{ isOn: true, current: undefined, read }}>
      <PersonCard name="Fi" color="blue" todos={todos} onToggle={vi.fn()} />
    </ReadingContext>,
  );
  return read;
}

describe('a person card in reading mode', () => {
  it('has no speaker on the card itself, only on the words of each row', () => {
    draw();
    expect(screen.queryByRole('button', { name: 'Read Fi' })).not.toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: /^Read aloud: / })).toHaveLength(todos.length);
  });

  it.each([
    { title: 'Feed the dogs', says: 'Feed the dogs. Not done yet.' },
    { title: 'Make my bed', says: 'Make my bed. Done.' },
  ])('reads a row on its own: $says', async ({ title, says }) => {
    const read = draw();
    await userEvent.click(screen.getByRole('button', { name: `Read aloud: ${title}` }));
    expect(read).toHaveBeenCalledExactlyOnceWith(says);
    expect(says.length).toBeLessThanOrEqual(MOST_SAID);
  });
});
