import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { starBank } from '@/test/wireFixtures';
import { StarBankSummary } from './StarBankSummary';

describe('StarBankSummary', () => {
  it('shows the balance and how far it is to a spin', () => {
    renderUi(<StarBankSummary bank={starBank()} />);
    expect(screen.getByText('12')).toBeInTheDocument();
    expect(screen.getByText('stars')).toBeInTheDocument();
    expect(screen.getByText('8 more stars for a surprise spin')).toBeInTheDocument();
    expect(screen.queryByRole('link')).not.toBeInTheDocument();
  });

  it('counts one star as one star', () => {
    renderUi(<StarBankSummary bank={starBank({ balance: 1, starsToSpin: 1 })} />);
    expect(screen.getByText('star')).toBeInTheDocument();
    expect(screen.getByText('1 more star for a surprise spin')).toBeInTheDocument();
  });

  it('says when there are enough stars, and links to the shop', () => {
    renderUi(<StarBankSummary bank={starBank({ balance: 22, starsToSpin: 0 })} to="/chores" />);
    expect(screen.getByText('Enough stars for a surprise spin')).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Reward shop' })).toHaveAttribute('href', '/chores');
  });
});
