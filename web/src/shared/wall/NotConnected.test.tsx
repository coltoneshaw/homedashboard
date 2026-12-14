import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { NotConnected } from './NotConnected';

describe('NotConnected', () => {
  it('says what will be here and what it is waiting for', () => {
    renderUi(
      <NotConnected
        title="House"
        body="Doors, the thermostat and who is home."
        needs="Home Assistant"
      />,
    );
    expect(screen.getByRole('heading', { level: 2, name: 'House' })).toBeInTheDocument();
    expect(screen.getByText('Doors, the thermostat and who is home.')).toBeInTheDocument();
    expect(screen.getByText('Not connected yet · needs Home Assistant')).toBeInTheDocument();
  });
});
