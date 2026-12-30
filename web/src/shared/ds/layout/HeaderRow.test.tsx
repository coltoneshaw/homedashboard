import { act, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { useState } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Button } from '../base/Button';
import { HeaderRow } from './HeaderRow';

// jsdom lays nothing out: every control is 120px wide, the More button the
// 44px of a md icon button, the row this wide.
function widths(row: number) {
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(row);
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function width(
    this: HTMLElement,
  ) {
    return this.getAttribute('aria-label') === 'More controls' ? 44 : 120;
  });
}

// The row measures on the shared queue, a microtask after the commit, and a
// fold that moves the controls asks once more.
async function settle() {
  for (const _pass of [1, 2, 3]) {
    await act(async () => {
      await Promise.resolve();
    });
  }
}

afterEach(() => {
  vi.restoreAllMocks();
});

async function draw() {
  renderUi(
    <HeaderRow
      room={10}
      lead={<h1>Goals</h1>}
      tools={
        <>
          <Button>Add goal</Button>
          <Button>Arrange</Button>
          <Button aria-haspopup="menu">Board</Button>
        </>
      }
    />,
  );
  await settle();
}

// A lead whose title changes in place, as a clock's minute or a date does.
function Changing() {
  const [title, setTitle] = useState('Meals');
  return (
    <HeaderRow
      room={5}
      lead={
        <h1>
          <span>{title}</span>
          <span data-detail> · December 14 to 20</span>
        </h1>
      }
      status={
        <Button
          onClick={() => {
            setTitle('Meals for the whole week');
          }}
        >
          Go
        </Button>
      }
    />
  );
}

describe('HeaderRow', () => {
  it.each([
    ['a wide window keeps the controls in the row', 1400, false],
    ['a narrow one folds them under More', 320, true],
  ])('%s', async (_name, row, isFolded) => {
    widths(row);
    await draw();
    expect(screen.queryByRole('button', { name: 'More controls' }) !== null).toBe(isFolded);
    // Folded and closed, the controls are not there to reach until More is tapped.
    expect(screen.queryByRole('button', { name: 'Arrange' }) === null).toBe(isFolded);
  });

  it('More opens the controls and Escape closes them', async () => {
    widths(320);
    await draw();
    const more = screen.getByRole('button', { name: 'More controls' });
    expect(more).toHaveAttribute('aria-expanded', 'false');
    await userEvent.click(more);
    expect(more).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByRole('group', { name: 'More controls' })).toContainElement(
      screen.getByRole('button', { name: 'Add goal' }),
    );
    await userEvent.keyboard('{Escape}');
    expect(more).toHaveAttribute('aria-expanded', 'false');
    expect(more).toHaveFocus();
  });

  // A control that opens a menu keeps More open, so its menu has the button to hang from.
  it.each([
    { control: 'Arrange', isOpen: 'false' },
    { control: 'Board', isOpen: 'true' },
  ])('after $control is used, More is open: $isOpen', async ({ control, isOpen }) => {
    widths(320);
    await draw();
    const more = screen.getByRole('button', { name: 'More controls' });
    await userEvent.click(more);
    await userEvent.click(screen.getByRole('button', { name: control }));
    expect(more).toHaveAttribute('aria-expanded', isOpen);
  });

  // More sits at the top: a phone page scrolled down to a tile must not jump up to it.
  it.each([
    [
      'a control in it is used',
      () => userEvent.click(screen.getByRole('button', { name: 'Arrange' })),
    ],
    ['Escape closes it', () => userEvent.keyboard('{Escape}')],
  ])('gives focus back to More without scrolling when %s', async (_when, close) => {
    widths(320);
    await draw();
    const more = screen.getByRole('button', { name: 'More controls' });
    await userEvent.click(more);
    const focus = vi.spyOn(more, 'focus');
    await close();
    expect(more).toHaveFocus();
    expect(focus).toHaveBeenCalledWith({ preventScroll: true });
  });

  it.each([
    // name, row width, Add goal in the row, Arrange in the row
    ['wide: everything in the row', 1400, true, true],
    ['the lead would be cut: the controls fold, the action stays', 620, true, false],
    ['the lead would get less than its room: the action folds too', 400, false, false],
  ])(
    '%s; the lock and PIN fold with the action',
    async (_name, row, isActionShown, isArrangeShown) => {
      widths(row);
      renderUi(
        <HeaderRow
          room={10}
          lead={<h1>Goals</h1>}
          status={
            <>
              <Button>Lock</Button>
              <Button>PIN</Button>
            </>
          }
          actions={<Button>Add goal</Button>}
          tools={<Button>Arrange</Button>}
        />,
      );
      await settle();
      expect(screen.queryByRole('button', { name: 'Lock' }) !== null).toBe(isActionShown);
      expect(screen.queryByRole('button', { name: 'PIN' }) !== null).toBe(isActionShown);
      expect(screen.queryByRole('button', { name: 'Add goal' }) !== null).toBe(isActionShown);
      expect(screen.queryByRole('button', { name: 'Arrange' }) !== null).toBe(isArrangeShown);
    },
  );

  it.each([
    // name, row width less its padding, the sound pill in the row
    ['390: title, bell and sound fit, so both stay', 358, true],
    ['320: the bell wins and the sound folds', 288, false],
  ])(
    'a phone with someone signed in keeps the title its room and the bell in the row; %s',
    async (_name, row, isSoundShown) => {
      // Buttons 44 each and the sound pill 80, the title 260, a box the sum of what is in it.
      vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(row);
      vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function width(
        this: HTMLElement,
      ): number {
        if (this.tagName === 'BUTTON') return this.textContent === 'Sound' ? 80 : 44;
        if (this.tagName === 'H1') return 260;
        return [...this.children].reduce(
          (total, child) => total + (child instanceof HTMLElement ? child.offsetWidth : 0),
          0,
        );
      });
      renderUi(
        <HeaderRow
          room={9}
          lead={<h1>What we have</h1>}
          says={<Button>Coming up</Button>}
          spare={<Button>Sound</Button>}
          status={
            <>
              <Button>Signed in</Button>
              <Button>Lock</Button>
            </>
          }
          tools={<Button>Arrange</Button>}
        />,
      );
      await settle();
      expect(screen.getByRole('heading', { name: 'What we have' })).toBeVisible();
      expect(screen.getByRole('button', { name: 'Coming up' })).toBeVisible();
      expect(screen.queryByRole('button', { name: 'Sound' }) !== null).toBe(isSoundShown);
      expect(screen.queryByRole('button', { name: 'Lock' })).toBeNull();
      await userEvent.click(screen.getByRole('button', { name: 'More controls' }));
      const more = screen.getByRole('group', { name: 'More controls' });
      expect(more).toContainElement(screen.getByRole('button', { name: 'Lock' }));
      expect(more).not.toContainElement(screen.getByRole('button', { name: 'Coming up' }));
      if (!isSoundShown)
        expect(more).toContainElement(screen.getByRole('button', { name: 'Sound' }));
    },
  );

  it.each([
    ['a wide row shows the range beside the title', 1400, true],
    ['a short one drops the range whole and keeps the title', 200, false],
  ])('%s', async (_name, row, isRangeShown) => {
    widths(row);
    renderUi(
      <HeaderRow
        room={5}
        lead={
          <h1>
            <span>Meals</span>
            <span data-detail> · December 14 to 20</span>
          </h1>
        }
        status={<Button>Lock</Button>}
      />,
    );
    await settle();
    expect(screen.getByText('Meals')).toBeVisible();
    if (isRangeShown) expect(screen.getByText('· December 14 to 20')).toBeVisible();
    else expect(screen.getByText('· December 14 to 20')).not.toBeVisible();
  });
  it.each([
    // name, row width; the lead is 250 and the lock 40
    ['a lead that fits by a pixel drops its range, so one answer holds', 291, false],
    ['a lead with half a rem to spare keeps it', 300, true],
  ])('%s', async (_name, row, isRangeShown) => {
    // Every box 10px a letter.
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(row);
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function width(
      this: HTMLElement,
    ): number {
      return this.textContent.length * 10;
    });
    renderUi(
      <HeaderRow
        room={5}
        lead={
          <h1>
            <span>Meals</span>
            <span data-detail> · December 14 to 20</span>
          </h1>
        }
        status={<Button>Lock</Button>}
      />,
    );
    await settle();
    if (isRangeShown) expect(screen.getByText('· December 14 to 20')).toBeVisible();
    else expect(screen.getByText('· December 14 to 20')).not.toBeVisible();
  });
  it('measures again when the words of the lead change in place, with no size moved', async () => {
    // Every box 10px a letter, so only the words decide.
    vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(300);
    vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockImplementation(function width(
      this: HTMLElement,
    ): number {
      return this.textContent.length * 10;
    });
    renderUi(<Changing />);
    await settle();
    expect(screen.getByText('· December 14 to 20')).toBeVisible();
    await userEvent.click(screen.getByRole('button', { name: 'Go' }));
    expect(screen.getByText('Meals for the whole week')).toBeVisible();
    expect(screen.getByText('· December 14 to 20')).not.toBeVisible();
  });
});
