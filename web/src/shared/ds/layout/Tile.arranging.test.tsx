import { screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { renderUi } from '@/test/renderUi';
import { Tile } from './Tile';
import { TileFrameContext } from './tileFrame';
import type { TileFrame } from './tileFrame';

const arranged: TileFrame = {
  size: '2x1',
  arranging: {
    drag: {
      'data-placement': 'tile',
      'data-arranging': true,
      onPointerDown: () => undefined,
      onPointerMove: () => undefined,
      onPointerUp: () => undefined,
      onPointerCancel: () => undefined,
    },
    controls: (name) => <button type="button" data-pick aria-label={name} />,
  },
};

describe('a tile that presses as a whole', () => {
  it.each([
    { state: 'planned', onPress: () => undefined, label: 'Dinner tonight' },
    { state: 'not planned yet (a parent can plan it)', onPress: () => undefined, label: 'Dinner' },
  ])('is picked while arranging, never pressed: $state', ({ onPress, label }) => {
    const { container } = renderUi(
      <TileFrameContext value={arranged}>
        <Tile label={label} onPress={onPress} pressLabel="Pick a dinner for tonight">
          <p>Not planned yet</p>
        </Tile>
      </TileFrameContext>,
    );
    expect(screen.getByRole('button', { name: label })).toBeVisible();
    // Its press and the rule that lifts a button above it would put the tile's own
    // button over the pick and leave nothing to pick: both are off.
    expect(screen.queryByRole('button', { name: 'Pick a dinner for tonight' })).toBeNull();
    expect(container.querySelector('[class*="pressable"]')).toBeNull();
  });

  it('presses when it is not being arranged', () => {
    const { container } = renderUi(
      <Tile label="Dinner" onPress={() => undefined} pressLabel="Pick a dinner for tonight">
        <p>Not planned yet</p>
      </Tile>,
    );
    expect(screen.getByRole('button', { name: 'Pick a dinner for tonight' })).toBeVisible();
    expect(container.querySelector('[class*="pressable"]')).not.toBeNull();
  });
});

describe('a tile the server hid or kept, while arranging', () => {
  it.each([
    {
      state: 'with an expand button',
      onOpen: () => undefined,
      words: 'Hidden now',
      isHidden: true,
    },
    { state: 'with no expand button', onOpen: undefined, words: 'Number failed', isHidden: false },
  ])(
    'has its icon in place of the expand button, the title whole: $state',
    ({ onOpen, words, isHidden }) => {
      renderUi(
        <TileFrameContext
          value={{ ...arranged, shown: { words, isHidden, onOpen: () => undefined } }}
        >
          <Tile label="Dinners this week" {...(onOpen && { onOpen })}>
            <p>Body</p>
          </Tile>
        </TileFrameContext>,
      );
      expect(screen.getByRole('button', { name: words })).toBeEnabled();
      expect(
        screen.queryByRole('button', { name: 'Open Dinners this week full screen' }),
      ).toBeNull();
      expect(screen.getByRole('heading', { name: 'Dinners this week' })).toHaveTextContent(
        /^Dinners this week$/,
      );
    },
  );
});
