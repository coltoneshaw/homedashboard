import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DinnerMarks } from './DinnerMarks';

const jo = { name: 'Jo', color: 'pink' };

describe('DinnerMarks', () => {
  it.each([
    {
      name: 'cook, time, then to-dos',
      props: {
        cook: jo,
        serveTime: '17:30',
        prep: [{ note: 'Start', atTime: '09:00', isDone: false }],
        toBuy: { count: 1, firstName: 'buns' },
      },
      words: ['Jo cooks', '5:30 PM', 'Start by 9:00 AM', 'Buy buns'],
    },
    {
      name: 'nobody set: the row starts at the time',
      props: { serveTime: '12:05' },
      words: ['12:05 PM'],
    },
    {
      name: 'no time set: no time shown',
      props: { cook: jo },
      words: ['Jo cooks'],
    },
    {
      name: 'several things to buy are a count',
      props: { toBuy: { count: 3, firstName: 'buns' } },
      words: ['Buy 3'],
    },
    {
      name: 'a step with no time has no by',
      props: { prep: [{ note: 'Thaw the chicken', isDone: false }] },
      words: ['Thaw the chicken'],
    },
    {
      name: 'nothing to buy shows nothing',
      props: { toBuy: { count: 0 } },
      words: [],
    },
  ])('$name', ({ props, words }) => {
    renderUi(<DinnerMarks {...props} />);
    const shown = words.map((word) => screen.getByText(word));
    for (const [index, element] of shown.entries()) {
      expect(element).toBeVisible();
      const next = shown[index + 1];
      if (next)
        expect(
          element.compareDocumentPosition(next) & Node.DOCUMENT_POSITION_FOLLOWING,
        ).toBeTruthy();
    }
    expect(screen.queryByText(/nobody/i)).toBeNull();
  });

  it('a done step stays, in the quiet tone, and an open one is attention', () => {
    renderUi(
      <DinnerMarks
        prep={[
          { note: 'Thaw', isDone: true },
          { note: 'Marinate', isDone: false },
        ]}
      />,
    );
    expect(screen.getByText('Thaw')).toHaveAttribute('style', expect.stringContaining('dimmed'));
    expect(screen.getByText('Marinate')).toHaveAttribute('style', expect.stringContaining('coral'));
  });

  it('ticks a step off', async () => {
    const onPrepToggle = vi.fn();
    renderUi(<DinnerMarks prep={[{ note: 'Thaw', isDone: false }]} onPrepToggle={onPrepToggle} />);
    await userEvent.click(screen.getByRole('checkbox', { name: 'Thaw' }));
    expect(onPrepToggle).toHaveBeenCalledWith(0, true);
  });
});
