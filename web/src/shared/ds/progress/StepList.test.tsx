import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NumbersHiddenContext } from '../base/numbersHidden';
import { StepList } from './StepList';

const steps = [
  { id: 1, label: 'Pick a date', state: 'done' as const },
  { id: 2, label: 'Ask Jo to book the hall', state: 'next' as const, note: 'by Sat, Dec 20' },
  { id: 3, label: 'Send the invites', state: 'open' as const },
  { id: 4, label: 'Order the cake', state: 'open' as const },
  { id: 5, label: 'Hang the banner', state: 'open' as const },
];

describe('StepList', () => {
  it('shows the next open steps and how many more there are', () => {
    renderUi(<StepList steps={steps} label="Plan Finn's party" limit={2} />);
    const list = screen.getByRole('list', { name: "Plan Finn's party" });
    const rows = within(list).getAllByRole('listitem');
    expect(rows).toHaveLength(3);
    expect(within(list).getAllByRole('img', { name: 'Done' })).toHaveLength(1);
    expect(within(list).getAllByRole('img', { name: 'Next' })).toHaveLength(1);
    expect(within(list).getAllByRole('img', { name: 'To do' })).toHaveLength(1);
    expect(screen.getByText('by Sat, Dec 20')).toBeVisible();
    expect(screen.getByText('Send the invites')).toBeVisible();
    expect(screen.queryByText('Order the cake')).not.toBeInTheDocument();
    expect(
      screen.getByText(
        (_, element) => element?.tagName === 'P' && element.textContent === 'and 2 more',
      ),
    ).toBeVisible();
  });

  it('says nothing about more when everything fits', () => {
    renderUi(<StepList steps={steps} label="Plan Finn's party" />);
    expect(screen.getByText('Hang the banner')).toBeVisible();
    expect(screen.queryByText(/more/)).not.toBeInTheDocument();
  });

  it('hides the count of more steps when numbers are hidden', () => {
    renderUi(
      <NumbersHiddenContext value={true}>
        <StepList steps={steps} label="Plan Finn's party" limit={1} />
      </NumbersHiddenContext>,
    );
    expect(screen.getByRole('img', { name: 'Hidden' })).toBeVisible();
    expect(screen.queryByText(/and 3 more/)).not.toBeInTheDocument();
  });
});
