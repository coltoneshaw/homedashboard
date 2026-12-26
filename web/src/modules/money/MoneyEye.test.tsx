import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { NumbersHiddenContext } from '@/shared/ds';
import { renderUi, stubApi } from '@/test/renderUi';
import { moneyAccounts, moneyBudget, session } from '@/test/wireFixtures';
import { AccountsTile } from './AccountsTile';
import { FlowTile } from './FlowTile';

const parent = () => session({ kind: 'pin', canAdmin: true, personId: 1, role: 'parent' });

describe('the eye on Money', () => {
  it('keeps a percent as written when the numbers are hidden', async () => {
    stubApi({
      'GET /session': parent,
      'GET /money/budget': () =>
        moneyBudget({
          flow: { inOutPercent: 82, months: [{ month: '2026-12-01', inOutPercent: 82 }] },
        }),
    });
    renderUi(
      <NumbersHiddenContext value={true}>
        <FlowTile settings={undefined} size="1x1" />
      </NumbersHiddenContext>,
    );
    expect(await screen.findByText('82%')).toBeInTheDocument();
  });

  it('hides the net amount when the numbers are hidden', async () => {
    stubApi({ 'GET /session': parent, 'GET /money/accounts': () => moneyAccounts() });
    renderUi(
      <NumbersHiddenContext value={true}>
        <AccountsTile settings={undefined} size="2x2" />
      </NumbersHiddenContext>,
    );
    expect(await screen.findByText('net')).toBeInTheDocument();
    expect(screen.queryByText(/12,720/)).toBeNull();
    expect(screen.queryByText(/13,360/)).toBeNull();
  });
});
