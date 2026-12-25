import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { TickRow } from '../tasks/TickRow';
import { ReadWords } from './Reading';
import { MOST_SAID, ReadingContext } from './readingContext';
import type { Reading } from './readingContext';

function draw(says: string | undefined, reading: Partial<Reading>) {
  const read = vi.fn();
  renderUi(
    <ReadingContext value={{ isOn: true, current: undefined, read, ...reading }}>
      <ReadWords says={says} name="Feed the dogs">
        Feed the dogs
      </ReadWords>
    </ReadingContext>,
  );
  return read;
}

describe('the words of a readable thing', () => {
  it.each([
    { name: 'reading mode is off', says: 'Feed the dogs', reading: { isOn: false } },
    { name: 'there is nothing to say', says: undefined, reading: {} },
    { name: 'the sentence is empty', says: '', reading: {} },
    {
      name: 'the sentence is more than the server takes',
      says: 'a'.repeat(MOST_SAID + 1),
      reading: {},
    },
  ])('are plain words, no button, when $name', ({ says, reading }) => {
    draw(says, reading);
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(screen.getByText('Feed the dogs')).toBeInTheDocument();
  });

  it('read the one thing when pressed, named "Read aloud: ..."', async () => {
    const read = draw('Feed the dogs. Not done.', {});
    await userEvent.click(screen.getByRole('button', { name: 'Read aloud: Feed the dogs' }));
    expect(read).toHaveBeenCalledExactlyOnceWith('Feed the dogs. Not done.');
  });

  it('read from the keyboard with Enter or Space', async () => {
    const read = draw('Feed the dogs. Not done.', {});
    await userEvent.tab();
    expect(screen.getByRole('button', { name: 'Read aloud: Feed the dogs' })).toHaveFocus();
    await userEvent.keyboard('{Enter}');
    await userEvent.keyboard(' ');
    expect(read).toHaveBeenCalledTimes(2);
  });

  it('show they are the one being read, and do not ask while the server says wait', () => {
    draw('Feed the dogs. Not done.', { current: 'Feed the dogs. Not done.', isPaused: true });
    const button = screen.getByRole('button', { name: 'Read aloud: Feed the dogs' });
    expect(button).toHaveAttribute('aria-pressed', 'true');
    expect(button).toHaveAttribute('aria-disabled', 'true');
  });

  it("say why a press failed, with the server's words, as a status", () => {
    draw('Feed the dogs. Not done.', {
      failed: { says: 'Feed the dogs. Not done.', words: 'The voice is not answering.' },
    });
    expect(screen.getByRole('status')).toHaveTextContent('The voice is not answering.');
  });

  it.each([
    { what: 'letters', says: 'a'.repeat(MOST_SAID) },
    { what: 'emoji (two UTF-16 units each, one character)', says: '🙂'.repeat(MOST_SAID) },
  ])('take a sentence of exactly the most, in $what', ({ says }) => {
    draw(says, {});
    expect(screen.getByRole('button', { name: 'Read aloud: Feed the dogs' })).toBeInTheDocument();
  });
});

function row(isOn = true) {
  const onChange = vi.fn();
  const read = vi.fn();
  renderUi(
    <ReadingContext value={{ isOn, current: undefined, read }}>
      <TickRow label="Feed the dogs" isDone={false} onChange={onChange} says="Feed the dogs" />
    </ReadingContext>,
  );
  return { onChange, read };
}

describe('a chore row with Read on', () => {
  it('reads on the words, ticks on the circle, and nothing is a button in a button', async () => {
    const { onChange, read } = row();
    const words = screen.getByRole('button', { name: 'Read aloud: Feed the dogs' });
    expect(words.parentElement?.closest('button')).toBeNull();
    await userEvent.click(words);
    expect(read).toHaveBeenCalledTimes(1);
    expect(onChange).not.toHaveBeenCalled();
    await userEvent.click(screen.getByRole('checkbox', { name: 'Feed the dogs' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(true);
  });

  it('is the same row as before with Read off: the whole row ticks, no words button', async () => {
    const { onChange } = row(false);
    expect(screen.queryByRole('button', { name: /Read aloud/ })).not.toBeInTheDocument();
    await userEvent.click(screen.getByRole('checkbox', { name: 'Feed the dogs' }));
    expect(onChange).toHaveBeenCalledExactlyOnceWith(true);
  });
});
