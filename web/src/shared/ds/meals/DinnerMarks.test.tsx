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
    expect(screen.getByText('Marinate')).toHaveAttribute(
      'style',
      expect.stringContaining('attention'),
    );
  });

  it('long to-dos wrap whole: every word is there, nothing is cut', () => {
    const prep = [
      { note: 'Take the pulled pork out of the freezer and into the fridge', isDone: false },
      {
        note: 'Pick up the buns and the rolls from the bakery on Main Street',
        atTime: '16:15',
        isDone: false,
      },
      { note: 'Ask the neighbors if they want to join us for dinner', isDone: false },
    ];
    const { container } = renderUi(
      <DinnerMarks
        cook={{ name: 'Alexandria', color: 'sky' }}
        serveTime="18:00"
        prep={prep}
        toBuy={{ count: 4 }}
      />,
    );
    for (const words of [
      'Alexandria cooks',
      '6:00 PM',
      'Take the pulled pork out of the freezer and into the fridge',
      'Pick up the buns and the rolls from the bakery on Main Street by 4:15 PM',
      'Ask the neighbors if they want to join us for dinner',
      'Buy 4',
    ]) {
      expect(screen.getByText(words)).toBeVisible();
    }
    expect(container.textContent).not.toMatch(/…|\.\.\./);
    for (const element of container.querySelectorAll<HTMLElement>('*')) {
      expect(element).not.toHaveAttribute('data-line-clamp');
      expect(element.style.textOverflow).toBe('');
      expect(element.style.overflow).not.toBe('hidden');
      expect(element.style.whiteSpace).not.toBe('nowrap');
    }
  });

  it('ticking one step reports its place and leaves the other', async () => {
    const onPrepToggle = vi.fn();
    renderUi(
      <DinnerMarks
        prep={[
          { note: 'Thaw', isDone: false },
          { note: 'Marinate', isDone: false },
        ]}
        onPrepToggle={onPrepToggle}
      />,
    );
    await userEvent.click(screen.getByRole('checkbox', { name: 'Marinate' }));
    expect(onPrepToggle).toHaveBeenCalledTimes(1);
    expect(onPrepToggle).toHaveBeenCalledWith(1, true);
  });

  it('ticks a step off', async () => {
    const onPrepToggle = vi.fn();
    renderUi(<DinnerMarks prep={[{ note: 'Thaw', isDone: false }]} onPrepToggle={onPrepToggle} />);
    await userEvent.click(screen.getByRole('checkbox', { name: 'Thaw' }));
    expect(onPrepToggle).toHaveBeenCalledWith(0, true);
  });
  it.each([
    { name: 'fits', room: 300, shows: 'Jo cooks' },
    { name: 'is too wide', room: 100, shows: 'Jo' },
  ])(
    'on one line, says who cooks in full when it $name, and "cooks" is always read',
    ({ room, shows }) => {
      // jsdom draws nothing, so the box and the words are given their widths.
      const width = vi
        .spyOn(HTMLElement.prototype, 'getBoundingClientRect')
        .mockReturnValue(DOMRect.fromRect({ width: room, height: 20 }));
      const whole = vi.spyOn(HTMLElement.prototype, 'scrollWidth', 'get').mockReturnValue(200);
      renderUi(<DinnerMarks isOneLine cook={jo} serveTime="18:30" />);
      const name = screen.getByText(/^Jo/);
      expect(name).toHaveTextContent('Jo cooks');
      expect(
        [...name.childNodes]
          .filter((each) => each.nodeType === Node.TEXT_NODE)
          .map((each) => each.textContent)
          .join(''),
      ).toBe(shows);
      width.mockRestore();
      whole.mockRestore();
    },
  );
});
