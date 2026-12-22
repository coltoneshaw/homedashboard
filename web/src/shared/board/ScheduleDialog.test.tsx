import { fireEvent, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import type { Schedule } from '@/lib/wire';
import { renderUi } from '@/test/renderUi';
import { paintHour, standIns } from './schedule';
import type { BoardTile } from './schedule';
import { ScheduleDialog } from './ScheduleDialog';

const tiles: BoardTile[] = [
  { id: 'leave', name: 'Leave times' },
  { id: 'plan', name: "Tomorrow's plan" },
  { id: 'jobs', name: 'Jobs' },
];

function open(
  properties: {
    schedule?: Schedule;
    kind?: 'tile' | 'view';
    tiles?: BoardTile[];
  } = {},
) {
  const onSave = vi.fn();
  renderUi(
    <ScheduleDialog
      subject="Leave times"
      kind={properties.kind ?? 'tile'}
      selfId="leave"
      tiles={properties.tiles ?? tiles}
      {...(properties.schedule && { schedule: properties.schedule })}
      onSave={onSave}
      onClose={() => undefined}
    />,
  );
  return onSave;
}

const cell = (name: string) => screen.getByRole('button', { name });

describe('paintHour', () => {
  it.each([
    [[0, 0, 0, 0, 0, 0, 0], 0, 6, true, [64, 0, 0, 0, 0, 0, 0]],
    [[64, 0, 0, 0, 0, 0, 0], 0, 6, false, [0, 0, 0, 0, 0, 0, 0]],
    [[0, 0, 0, 0, 0, 0, 0], 6, 23, true, [0, 0, 0, 0, 0, 0, 1 << 23]],
  ])('%j day %i hour %i on=%s', (hours, day, hour, isOn, expected) => {
    expect(paintHour(hours, day, hour, isOn)).toEqual(expected);
  });
});

describe('standIns', () => {
  it('never offers the tile itself nor one it already stands in for', () => {
    const list: BoardTile[] = [
      ...tiles,
      {
        id: 'night',
        name: 'Night',
        schedule: {
          hours: [1, 1, 1, 1, 1, 1, 1],
          whileOff: 'replace',
          replaceWith: 'leave',
        },
      },
    ];
    expect(standIns('leave', list).map((tile) => tile.id)).toEqual(['plan', 'jobs']);
  });
});

describe('ScheduleDialog', () => {
  it('saves nothing for Always', async () => {
    const onSave = open({
      schedule: { hours: [1, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Always' }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith();
  });

  it('paints hours by dragging over squares and saves them', async () => {
    const onSave = open();
    await userEvent.click(screen.getByRole('button', { name: 'Only at set times' }));
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    fireEvent.pointerDown(cell('Mon 6:00'));
    fireEvent.pointerUp(cell('Mon 6:00'));
    expect(cell('Mon 6:00')).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({
      hours: [64, 0, 0, 0, 0, 0, 0],
      whileOff: 'closeUp',
    });
  });

  it('paints with the keyboard and clears a painted square', async () => {
    open({ schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' } });
    // The dialog moves focus into itself as it opens; wait for that before taking it.
    await new Promise((resolve) => setTimeout(resolve, 100));
    cell('Tue 6:00').focus();
    await userEvent.keyboard('{Enter}');
    expect(cell('Tue 6:00')).toHaveAttribute('aria-pressed', 'true');
    await userEvent.keyboard(' ');
    expect(cell('Tue 6:00')).toHaveAttribute('aria-pressed', 'false');
  });

  it('lets a finger scroll the grid and turns a square over by a tap, even the last hour', () => {
    const onSave = open({
      schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' },
    });
    const grid = screen.getByRole('group', { name: 'Days and hours it shows' });
    // A touch never starts a drag, so the scroller is free to move under the finger.
    fireEvent.pointerDown(cell('Sun 23:00'), { pointerType: 'touch' });
    fireEvent.pointerMove(cell('Sun 22:00'), { pointerType: 'touch' });
    fireEvent.pointerUp(cell('Sun 22:00'), { pointerType: 'touch' });
    expect(grid.querySelectorAll('[aria-pressed="true"]')).toHaveLength(1);
    fireEvent.click(cell('Sun 23:00'));
    expect(cell('Sun 23:00')).toHaveAttribute('aria-pressed', 'true');
    fireEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({
      hours: [64, 0, 0, 0, 0, 0, 1 << 23],
      whileOff: 'closeUp',
    });
  });

  it('opens scrolled to the first painted hour', () => {
    const offset = vi.spyOn(HTMLElement.prototype, 'offsetTop', 'get').mockImplementation(function (
      this: HTMLElement,
    ) {
      return Number(this.dataset['hour'] ?? 0) * 40;
    });
    open({
      schedule: { hours: [0, 0, 0, 0, 0, 0, 1 << 18], whileOff: 'closeUp' },
    });
    const scroller = screen.getByRole('group', {
      name: 'Days and hours it shows',
    }).parentElement;
    expect(scroller?.scrollTop).toBe(18 * 40);
    offset.mockRestore();
  });

  it('paints a whole day, then Clear takes every hour off', async () => {
    open({ schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' } });
    await userEvent.click(screen.getByRole('button', { name: 'Every hour of Wed' }));
    expect(cell('Wed 23:00')).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(screen.getByRole('button', { name: 'Clear' }));
    expect(cell('Mon 6:00')).toHaveAttribute('aria-pressed', 'false');
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
  });

  it('does not offer the tile itself to show in its place', async () => {
    const onSave = open({
      schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' },
    });
    await userEvent.click(screen.getByRole('button', { name: 'Another tile shows' }));
    const picker = screen.getByRole('group', {
      name: 'Which tile shows in its place',
    });
    expect(picker).not.toHaveTextContent('Leave times');
    expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
    await userEvent.click(screen.getByRole('button', { name: "Tomorrow's plan" }));
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({
      hours: [64, 0, 0, 0, 0, 0, 0],
      whileOff: 'replace',
      replaceWith: 'plan',
    });
  });

  it('a whole view has only hours', async () => {
    const onSave = open({
      kind: 'view',
      schedule: { hours: [64, 0, 0, 0, 0, 0, 0] },
    });
    expect(screen.queryByText('When it is off')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({ hours: [64, 0, 0, 0, 0, 0, 0] });
  });
});
