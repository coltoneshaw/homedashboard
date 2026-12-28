import { screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { samplePeople } from '../fixtures/peopleFixtures';
import { contrast, READABLE } from '../theme/legible';
import { personColours, surfaces } from '../theme/tokens';
import { FacePicker } from './FacePicker';
import { WhoDialog } from './WhoDialog';

const more = [
  ...samplePeople,
  { id: 91, name: 'Ash', color: 'orange' },
  { id: 92, name: 'Bea', color: 'teal' },
];

describe('FacePicker', () => {
  // The card is the person's color and its words are the dark ink (--wall-on-fill), in both schemes.
  it.each(personColours.map((color) => [color.name, color.value] as const))(
    'reads on a %s card',
    (_name, card) => {
      expect(contrast(surfaces.onFill, card)).toBeGreaterThanOrEqual(READABLE);
    },
  );

  it.each([
    { case: 'one person', people: samplePeople.slice(0, 1) },
    { case: 'the family', people: samplePeople },
    { case: 'more than fit in a row', people: more },
  ])('makes each card one press for $case', async ({ people }) => {
    const onPick = vi.fn();
    renderUi(<FacePicker people={people} onPick={onPick} />);
    expect(screen.getAllByRole('button')).toHaveLength(people.length);
    for (const person of people) {
      await userEvent.click(screen.getByRole('button', { name: person.name }));
      expect(onPick).toHaveBeenLastCalledWith(person.id);
    }
    expect(screen.queryByRole('heading')).not.toBeInTheDocument();
  });
});

describe('WhoDialog', () => {
  it('asks, takes the card pressed and closes', async () => {
    const onPick = vi.fn();
    const onClose = vi.fn();
    renderUi(
      <WhoDialog
        opened
        title="Who is it?"
        people={samplePeople}
        onPick={onPick}
        onClose={onClose}
      />,
    );
    const dialog = await screen.findByRole('dialog', { name: 'Who is it?' });
    await userEvent.click(within(dialog).getByRole('button', { name: samplePeople[2].name }));
    expect(onPick).toHaveBeenCalledWith(samplePeople[2].id);
    expect(onClose).toHaveBeenCalled();
  });
});
