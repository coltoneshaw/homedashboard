import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Button } from '../base/Button';
import { HeaderRow } from './HeaderRow';

// jsdom lays nothing out: every control is 120px wide, the row this wide.
function widths(row: number) {
  vi.spyOn(HTMLElement.prototype, 'clientWidth', 'get').mockReturnValue(row);
  vi.spyOn(HTMLElement.prototype, 'offsetWidth', 'get').mockReturnValue(120);
}

afterEach(() => {
  vi.restoreAllMocks();
});

function draw() {
  renderUi(
    <HeaderRow
      room={10}
      lead={<h1>Goals</h1>}
      tools={
        <>
          <Button>Add goal</Button>
          <Button>Arrange</Button>
        </>
      }
    />,
  );
}

describe('HeaderRow', () => {
  it.each([
    ['a wide window keeps the controls in the row', 1400, false],
    ['a narrow one folds them under More', 320, true],
  ])('%s', (_name, row, isFolded) => {
    widths(row);
    draw();
    expect(screen.queryByRole('button', { name: 'More controls' }) !== null).toBe(isFolded);
    // Folded and closed, the controls are not there to reach until More is tapped.
    expect(screen.queryByRole('button', { name: 'Arrange' }) === null).toBe(isFolded);
  });

  it('More opens the controls and Escape closes them', async () => {
    widths(320);
    draw();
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

  it('closes More once a control in it is used', async () => {
    widths(320);
    draw();
    const more = screen.getByRole('button', { name: 'More controls' });
    await userEvent.click(more);
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    expect(more).toHaveAttribute('aria-expanded', 'false');
  });

  it('gives focus back to More when a control used in it closes it', async () => {
    widths(320);
    draw();
    const more = screen.getByRole('button', { name: 'More controls' });
    await userEvent.click(more);
    await userEvent.click(screen.getByRole('button', { name: 'Arrange' }));
    expect(more).toHaveFocus();
  });

  it.each([
    // name, row width, Add goal in the row, Arrange in the row
    ['wide: everything in the row', 1400, true, true],
    ['the lead would be cut: the controls fold, the action stays', 500, true, false],
    ['the lead would get less than its room: the action folds too', 400, false, false],
  ])('%s; the lock and PIN never fold', (_name, row, isActionShown, isArrangeShown) => {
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
    expect(screen.getByRole('button', { name: 'Lock' })).toBeVisible();
    expect(screen.getByRole('button', { name: 'PIN' })).toBeVisible();
    expect(screen.queryByRole('button', { name: 'Add goal' }) !== null).toBe(isActionShown);
    expect(screen.queryByRole('button', { name: 'Arrange' }) !== null).toBe(isArrangeShown);
  });

  it.each([
    ['a wide row shows the range beside the title', 1400, true],
    ['a short one drops the range whole and keeps the title', 200, false],
  ])('%s', (_name, row, isRangeShown) => {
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
    expect(screen.getByText('Meals')).toBeVisible();
    if (isRangeShown) expect(screen.getByText('· December 14 to 20')).toBeVisible();
    else expect(screen.getByText('· December 14 to 20')).not.toBeVisible();
  });
});
