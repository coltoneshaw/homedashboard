import { screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { samplePeople } from '../fixtures/peopleFixtures';
import { PeoplePicker } from './PeoplePicker';

describe('PeoplePicker', () => {
  it('shows each face offered, pressed when picked', () => {
    renderUi(<PeoplePicker label="For" people={samplePeople} picked={[2]} onChange={vi.fn()} />);
    expect(screen.getByRole('group', { name: 'For' })).toBeVisible();
    for (const person of samplePeople) {
      expect(screen.getByRole('button', { name: person.name })).toHaveAttribute(
        'aria-pressed',
        String(person.id === 2),
      );
    }
  });

  it.each([
    { name: 'several: a tap adds', isSingle: false, picked: [1], tap: 'Wren', next: [1, 4] },
    { name: 'one: a tap replaces', isSingle: true, picked: [1], tap: 'Wren', next: [4] },
    {
      name: 'several: a tap again unpicks',
      isSingle: false,
      picked: [1, 4],
      tap: 'Alex',
      next: [4],
    },
    { name: 'one: a tap again unpicks', isSingle: true, picked: [1], tap: 'Alex', next: [] },
  ])('$name', async ({ isSingle, picked, tap, next }) => {
    const onChange = vi.fn();
    renderUi(
      <PeoplePicker
        label="Who"
        people={samplePeople}
        picked={picked}
        onChange={onChange}
        isSingle={isSingle}
      />,
    );
    await userEvent.click(screen.getByRole('button', { name: tap }));
    expect(onChange).toHaveBeenCalledWith(next);
  });

  it('offers only who the caller passes', () => {
    renderUi(
      <PeoplePicker label="For" people={samplePeople.slice(2, 3)} picked={[]} onChange={vi.fn()} />,
    );
    expect(screen.getAllByRole('button')).toHaveLength(1);
    expect(screen.getByRole('button', { name: 'Fi' })).toBeVisible();
  });
});
