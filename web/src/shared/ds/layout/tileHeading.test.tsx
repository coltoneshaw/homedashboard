import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Title } from '../base/Title';
import { Tile } from './Tile';

describe('a tile in the page outline', () => {
  it("makes the tile's label a level 2 heading and a big number not a heading", () => {
    renderUi(
      <>
        <Title order={1}>Chores</Title>
        <Tile label="Family stars">
          <Title order={1} isHeading={false}>
            5
          </Title>
        </Tile>
      </>,
    );
    expect(screen.getAllByRole('heading').map((each) => each.textContent)).toEqual([
      'Chores',
      'Family stars',
    ]);
    expect(screen.getByRole('heading', { level: 2, name: 'Family stars' })).toBeVisible();
  });
});
