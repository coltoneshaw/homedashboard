import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { TickRow } from '../tasks/TickRow';
import { ReadHere } from './Reading';
import { MOST_SAID, ReadingContext } from './readingContext';
import type { Reading } from './readingContext';

function draw(says: string | undefined, reading: Partial<Reading>) {
  const read = vi.fn();
  renderUi(
    <ReadingContext value={{ isOn: true, current: undefined, read, ...reading }}>
      <ReadHere says={says} name="Feed the dogs" />
    </ReadingContext>,
  );
  return read;
}

describe('the small speaker', () => {
  it.each([
    { name: 'reading mode is off', says: 'Feed the dogs', reading: { isOn: false } },
    { name: 'there is nothing to say', says: undefined, reading: {} },
    { name: 'the sentence is empty', says: '', reading: {} },
    {
      name: 'the sentence is more than the server takes',
      says: 'a'.repeat(MOST_SAID + 1),
      reading: {},
    },
  ])('is not drawn when $name', ({ says, reading }) => {
    draw(says, reading);
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
  });

  it('reads the one thing it is named for when pressed', async () => {
    const read = draw('Feed the dogs. Not done.', {});
    await userEvent.click(screen.getByRole('button', { name: 'Read Feed the dogs' }));
    expect(read).toHaveBeenCalledExactlyOnceWith('Feed the dogs. Not done.');
  });

  it('shows it is the one being read, and does not ask while the server says wait', () => {
    draw('Feed the dogs. Not done.', { current: 'Feed the dogs. Not done.', isPaused: true });
    const button = screen.getByRole('button', { name: 'Read Feed the dogs' });
    expect(button).toHaveAttribute('aria-pressed', 'true');
    expect(button).toBeDisabled();
  });

  it.each([
    { what: 'letters', says: 'a'.repeat(MOST_SAID) },
    { what: 'emoji (two UTF-16 units each, one character)', says: '🙂'.repeat(MOST_SAID) },
  ])('takes a sentence of exactly the most, in $what', ({ says }) => {
    draw(says, {});
    expect(screen.getByRole('button', { name: 'Read Feed the dogs' })).toBeInTheDocument();
  });
});

describe('a row with a speaker', () => {
  it('reads without ticking the row', async () => {
    const read = vi.fn();
    const onChange = vi.fn();
    renderUi(
      <ReadingContext value={{ isOn: true, current: undefined, read }}>
        <TickRow label="Feed the dogs" isDone={false} onChange={onChange} says="Feed the dogs" />
      </ReadingContext>,
    );
    await userEvent.click(screen.getByRole('button', { name: 'Read Feed the dogs' }));
    expect(read).toHaveBeenCalledTimes(1);
    expect(onChange).not.toHaveBeenCalled();
  });

  it('draws no speaker, and the same row, with reading mode off', () => {
    renderUi(
      <TickRow label="Feed the dogs" isDone={false} onChange={vi.fn()} says="Feed the dogs" />,
    );
    expect(screen.queryByRole('button', { name: /Read/ })).not.toBeInTheDocument();
    expect(screen.getByRole('checkbox', { name: 'Feed the dogs' })).toBeInTheDocument();
  });
});

describe('the speaker beside a row', () => {
  it("is never inside the row's own button", () => {
    renderUi(
      <ReadingContext value={{ isOn: true, current: undefined, read: vi.fn() }}>
        <TickRow label="Feed the dogs" isDone={false} onChange={vi.fn()} says="Feed the dogs" />
      </ReadingContext>,
    );
    const speaker = screen.getByRole('button', { name: 'Read Feed the dogs' });
    expect(speaker.parentElement?.closest('button')).toBeNull();
  });
});
