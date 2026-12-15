import type { ReactNode } from 'react';
import { TileFrameContext } from '@/shared/ds';
import { FrameContext } from './frame';

/**
For what a widget draws beside its tile: a dialog, a picker. Whatever is
inside is not in the tile's place on the board, so a tile in there keeps
its own shape and never shows the arranging controls.
*/
export function OffBoard({ children }: { children: ReactNode }) {
  return (
    <FrameContext value={undefined}>
      <TileFrameContext value={undefined}>{children}</TileFrameContext>
    </FrameContext>
  );
}
