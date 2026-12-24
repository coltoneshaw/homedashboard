import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Title } from '../base/Title';
import { PageBar } from './PageBar';
import { Sheet } from './Sheet';
import { Tile } from './Tile';
import { WallHeader } from './WallHeader';
import { WallScreen } from './WallScreen';

function Tiles() {
  return (
    <Tile label="Family stars">
      <Title order={1} isHeading={false}>
        5
      </Title>
    </Tile>
  );
}

const screenProperties = { active: '/chores', nav: [], people: [] } as const;

describe('a tile in the outline', () => {
  it('is one under the page title: a level 2 under the PageBar, and a big number is no heading', () => {
    renderUi(
      <WallScreen {...screenProperties} header={<PageBar title="Chores" />}>
        <Tiles />
      </WallScreen>,
    );
    expect(screen.getAllByRole('heading').map((each) => each.textContent)).toEqual([
      'Chores',
      'Family stars',
    ]);
    expect(screen.getByRole('heading', { level: 1, name: 'Chores' })).toBeVisible();
    expect(screen.getByRole('heading', { level: 2, name: 'Family stars' })).toBeVisible();
  });

  it("is a level 2 on the wall, under the clock's level 1", () => {
    renderUi(
      <WallScreen
        {...screenProperties}
        header={<WallHeader time="10:05" date="Monday, December 14" pills={[]} />}
      >
        <Tiles />
      </WallScreen>,
    );
    expect(screen.getByRole('heading', { level: 1 })).toBeVisible();
    expect(screen.getByRole('heading', { level: 2, name: 'Family stars' })).toBeVisible();
  });

  it("is a level 2 inside a sheet, under the sheet's level 1 title", () => {
    renderUi(
      <Sheet isOpen onClose={() => undefined} title="Up for grabs">
        <Tiles />
      </Sheet>,
    );
    expect(screen.getByRole('heading', { level: 1, name: 'Up for grabs' })).toBeVisible();
    expect(screen.getByRole('heading', { level: 2, name: 'Family stars' })).toBeVisible();
  });
});
