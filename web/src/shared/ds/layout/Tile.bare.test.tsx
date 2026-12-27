import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Badge } from '../base/Badge';
import { Button } from '../base/Button';
import { Tile } from './Tile';

describe('a tile with no label', () => {
  it.each([
    { what: 'an action', actions: <Button kind="quiet">Log</Button>, seen: 'Log' },
    { what: 'a status', actions: <Badge tone="attention">Overdue</Badge>, seen: 'Overdue' },
  ])('still draws $what, with no heading', ({ actions, seen }) => {
    renderUi(
      <Tile name="Read 12 books" actions={actions}>
        Body
      </Tile>,
    );
    expect(screen.getByText(seen)).toBeVisible();
    expect(screen.queryByRole('heading')).toBeNull();
  });

  it('draws the open button, named by its name', () => {
    renderUi(
      <Tile name="Our year" onOpen={() => undefined}>
        Body
      </Tile>,
    );
    expect(screen.getByRole('button', { name: 'Open Our year full screen' })).toBeVisible();
  });
});
