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
  properties: { schedule?: Schedule; kind?: 'tile' | 'view'; tiles?: BoardTile[] } = {},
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
        schedule: { hours: [1, 1, 1, 1, 1, 1, 1], whileOff: 'replace', replaceWith: 'leave' },
      },
    ];
    expect(standIns('leave', list).map((tile) => tile.id)).toEqual(['plan', 'jobs']);
  });
});

describe('ScheduleDialog', () => {
  it('saves nothing for Always', async () => {
    const onSave = open({ schedule: { hours: [1, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' } });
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
    expect(onSave).toHaveBeenCalledWith({ hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' });
  });

  it('paints with the keyboard and clears a painted square', () => {
    open({ schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' } });
    fireEvent.keyDown(cell('Tue 6:00'), { key: 'Enter' });
    expect(cell('Tue 6:00')).toHaveAttribute('aria-pressed', 'true');
    fireEvent.keyDown(cell('Tue 6:00'), { key: ' ' });
    expect(cell('Tue 6:00')).toHaveAttribute('aria-pressed', 'false');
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
    const onSave = open({ schedule: { hours: [64, 0, 0, 0, 0, 0, 0], whileOff: 'closeUp' } });
    await userEvent.click(screen.getByRole('button', { name: 'Another tile shows' }));
    const picker = screen.getByRole('group', { name: 'Which tile shows in its place' });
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
    const onSave = open({ kind: 'view', schedule: { hours: [64, 0, 0, 0, 0, 0, 0] } });
    expect(screen.queryByText('When it is off')).toBeNull();
    await userEvent.click(screen.getByRole('button', { name: 'Save' }));
    expect(onSave).toHaveBeenCalledWith({ hours: [64, 0, 0, 0, 0, 0, 0] });
  });
});
