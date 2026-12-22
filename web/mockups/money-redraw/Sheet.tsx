import { Box } from '@mantine/core';
import type { ComponentType } from 'react';
import { BudgetTile } from '@/modules/money/LimitsTile';
import { SavingsTile } from '@/modules/money/SavingsTile';
import { SpendCalendarTile, WentTile } from '@/modules/money/SpendTiles';
import { BudgetUsedTile, DaysLeftTile } from '@/modules/money/UsedTiles';
import { FrameContext } from '@/shared/board/frame';
import { KidKeptTile, KidSpendingTile } from '@/modules/money/KidMoneyTiles';
import { KidKeptTile as KeptAfter, KidSpendingTile as KidSpendAfter } from './after/KidTiles';
import { TileFrameContext } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { BudgetUsedTile as UsedAfter, DaysLeftTile as DaysAfter } from './after/UsedTiles';
import { SavingsTile as SavingsAfter } from './after/SavingsTile';
import { SpendCalendarTile as SpendAfter, WentTile as WentAfter } from './after/SpendTiles';

interface Props {
  size: TileSize;
  settings: unknown;
}
type Tile = ComponentType<Props>;

/**
Every tile on the sheet, as it is on main and as it is redrawn. The ones
that are not part of the redraw are the same component in both.
*/
const tiles = {
  used: { before: BudgetUsedTile, after: UsedAfter },
  days: { before: DaysLeftTile as Tile, after: DaysAfter as Tile },
  savings: { before: SavingsTile, after: SavingsAfter },
  spend: { before: SpendCalendarTile, after: SpendAfter },
  went: { before: WentTile, after: WentAfter },
  budget: { before: BudgetTile, after: BudgetTile },
  kidspend: { before: KidSpendingTile as Tile, after: KidSpendAfter as Tile },
  kidkept: { before: KidKeptTile as Tile, after: KeptAfter as Tile },
} as const;

type Name = keyof typeof tiles;
type Version = 'before' | 'after';

/**
What a board gives its tiles: here, Fi's board, so the kid's tiles take her colour.
*/
const kidFrame = {
  placement: { id: 'sample', widget: 'sample', size: '2x1' },
  sizes: [],
  personId: 3,
  isArranging: false,
  onResize: () => undefined,
} as const;

function sizeOf(size: TileSize) {
  const [cols = '1', rows = '1'] = size.split('x');
  return { cols: Number(cols), rows: Number(rows) };
}

function Cell({
  name,
  size,
  version,
  at,
}: {
  name: Name;
  size: TileSize;
  version: Version;
  at?: { col: number; row: number };
}) {
  const Tile = tiles[name][version];
  const { cols, rows } = sizeOf(size);
  return (
    <Box
      data-tile={`${name}-${size}`}
      style={{
        gridColumn: at ? `${at.col} / span ${cols}` : `span ${cols}`,
        gridRow: at ? `${at.row} / span ${rows}` : `span ${rows}`,
        minWidth: 0,
        minHeight: 0,
      }}
    >
      <FrameContext value={kidFrame}>
        <TileFrameContext value={{ size }}>
          <Tile size={size} settings={undefined} />
        </TileFrameContext>
      </FrameContext>
    </Box>
  );
}

/**
The size sheet at the wall: six cells across, as the wall board is, each 403
wide and 300 tall at 2560. A page is four rows, one screen. A cell is placed
by hand so each tile's sizes sit together.
*/
const WALL: Record<string, readonly [Name, TileSize, number, number][]> = {
  '1': [
    ['used', '2x2', 1, 1],
    ['used', '2x1', 3, 1],
    ['used', '1x1', 3, 2],
    ['days', '1x1', 4, 2],
    ['savings', '2x1', 5, 1],
    ['savings', '1x1', 5, 2],
    ['went', '2x2', 1, 3],
    ['went', '2x1', 3, 3],
    ['went', '1x1', 3, 4],
  ],
  '2': [
    ['budget', '2x2', 1, 1],
    ['budget', '2x1', 3, 1],
    ['budget', '1x1', 3, 2],
    ['spend', '1x1', 4, 2],
    ['spend', '2x2', 5, 1],
    ['spend', '2x1', 1, 3],
  ],
};

/**
The phone: one column, each tile as it stacks.
*/
const PHONE: readonly [Name, TileSize][] = [
  ['used', '2x2'],
  ['days', '1x1'],
  ['budget', '2x1'],
  ['spend', '2x1'],
  ['went', '2x1'],
  ['savings', '2x1'],
];

/**
Reads the address: ?view=wall|phone|tile and ?version=before|after; for a tile, ?name= and ?size=.
*/
export function Sheet() {
  const query = new URLSearchParams(location.search);
  const view = query.get('view') ?? 'wall';
  const version: Version = query.get('version') === 'before' ? 'before' : 'after';
  const wall = {
    display: 'grid',
    gridTemplateColumns: 'repeat(6, 1fr)',
    gridAutoRows: 'calc(var(--mantine-spacing-xl) * 9.4)',
    gap: 'var(--mantine-spacing-md)',
  } as const;
  if (view === 'phone') {
    return (
      <Box p="md" style={{ display: 'grid', gap: 'var(--mantine-spacing-md)' }}>
        {PHONE.map(([name, size]) => (
          <Box key={name} style={{ display: 'grid' }} {...(size === '2x2' && { h: 'calc(100vw - 32px)' })}>
            <Cell name={name} size={size} version={version} />
          </Box>
        ))}
      </Box>
    );
  }
  if (view === 'tile') {
    const name = (query.get('name') ?? 'used') as Name;
    const size = (query.get('size') ?? '2x1') as TileSize;
    const { cols, rows } = sizeOf(size);
    return (
      <Box
        p="md"
        style={{
          display: 'grid',
          gridTemplateColumns: `repeat(${cols}, 403px)`,
          gridAutoRows: 'calc(var(--mantine-spacing-xl) * 9.4)',
          gap: 'var(--mantine-spacing-md)',
          width: 'max-content',
          height: rows ? undefined : undefined,
        }}
      >
        <Cell name={name} size={size} version={version} />
      </Box>
    );
  }
  return (
    <Box p="xl" style={wall}>
      {(WALL[query.get('page') ?? '1'] ?? []).map(([name, size, col, row]) => (
        <Cell key={`${name}${size}`} name={name} size={size} version={version} at={{ col, row }} />
      ))}
    </Box>
  );
}
