import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { MoreLine } from './MoreLine';

describe('MoreLine with short words', () => {
  it.each([
    { all: 1, words: '1 event', button: 'Show all 1 event on Mon 14' },
    { all: 4, words: '4 events', button: 'Show all 4 events on Mon 14' },
  ])('says "$words" on the line and names the day on the button', ({ all, words, button }) => {
    renderUi(
      <MoreLine
        count={all}
        total={all}
        noun="events on Mon 14"
        singular="event on Mon 14"
        short={{ one: 'event', many: 'events' }}
        onOpen={() => undefined}
      />,
    );
    expect(screen.getByText(words)).toBeVisible();
    expect(screen.getByRole('button', { name: button })).toBeVisible();
  });
});
