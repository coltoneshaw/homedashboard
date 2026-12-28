import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { DayPopOut } from './DayPopOut';
import type { DayPopOutLine } from './DayPopOut';

const lines: DayPopOutLine[] = [
  { id: 'a', text: 'Soccer', colors: ['blue'], time: '9:30' },
  { id: 'b', text: 'Birthday', colors: [], kind: 'special' },
  { id: 'c', text: 'Fair', colors: [] },
];

describe('a day opened from the month', () => {
  it('is titled by the day and lists each event with its time', async () => {
    renderUi(<DayPopOut day="2026-12-22" lines={lines} onClose={vi.fn()} />);
    const dialog = within(await screen.findByRole('dialog', { name: 'Tuesday, December 22' }));
    expect(dialog.getByText('9:30')).toBeVisible();
    expect(dialog.getByText('Soccer')).toBeVisible();
    expect(dialog.getByText('All day')).toBeVisible();
    expect(dialog.getByText('Birthday')).toBeVisible();
  });

  it.each([
    { what: 'an event', name: /Soccer/, called: 'pick', with: 'a' },
    { what: 'Add event', name: 'Add event', called: 'add', with: '2026-12-22' },
  ])('says which when $what is pressed', async ({ name, called, with: argument }) => {
    const onPick = vi.fn();
    const onAdd = vi.fn();
    renderUi(
      <DayPopOut day="2026-12-22" lines={lines} onClose={vi.fn()} onPick={onPick} onAdd={onAdd} />,
    );
    await userEvent.click(await screen.findByRole('button', { name }));
    expect(called === 'pick' ? onPick : onAdd).toHaveBeenCalledExactlyOnceWith(argument);
  });

  it.each([
    { who: 'anyone who cannot add', onAdd: undefined, adds: 0 },
    { who: 'a parent', onAdd: vi.fn(), adds: 1 },
  ])('shows Add event to $who on an empty day', async ({ onAdd, adds }) => {
    renderUi(<DayPopOut day="2026-12-23" lines={[]} onClose={vi.fn()} {...(onAdd && { onAdd })} />);
    expect(await screen.findByText('Nothing on')).toBeVisible();
    expect(screen.queryAllByRole('button', { name: 'Add event' })).toHaveLength(adds);
  });

  it('is closed with no day', () => {
    renderUi(<DayPopOut lines={lines} onClose={vi.fn()} />);
    expect(screen.queryByRole('dialog')).toBeNull();
  });
});
