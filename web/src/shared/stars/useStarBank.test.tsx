import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { QueryState } from '@/shared/ui/QueryState';
import { StarBankSummary } from '@/shared/wall/StarBankSummary';
import { json, renderUi, stubApi } from '@/test/renderUi';
import { starBank } from '@/test/wireFixtures';
import { useStarBank } from './useStarBank';

function Bank() {
  const bank = useStarBank();
  return (
    <QueryState query={bank} variant="wall" errorTitle="Could not load the stars">
      {(data) => <StarBankSummary bank={data} />}
    </QueryState>
  );
}

describe('useStarBank', () => {
  it("gives the family's bank", async () => {
    stubApi({ 'GET /api/v1/stars': () => json(starBank()) });
    renderUi(<Bank />);
    expect(await screen.findByText('8 more stars for a surprise spin')).toBeInTheDocument();
  });

  it('reports a failure', async () => {
    stubApi({ 'GET /api/v1/stars': () => json({ detail: 'Database is down' }, 500) });
    renderUi(<Bank />);
    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent('Could not load the stars');
    expect(alert).toHaveTextContent('Database is down');
  });
});
