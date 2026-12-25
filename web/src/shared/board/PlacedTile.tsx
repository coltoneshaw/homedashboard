import { useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Tile, TileClaimContext, TileFrameContext } from '@/shared/ds';
import type { TileClaim, TileFrame } from '@/shared/ds';

/**
Whether a place is drawn with no Tile in it while it is arranged. A Tile claims
its place as it mounts (`TileClaim`), before the screen paints; the place
looks once when arranging begins, after what is in it has mounted, and again
whenever the last Tile goes or the first comes. Only while arranging: with
Arrange off nothing is wrapped, and the tree is the widget's own.
*/
function useTileClaims(isArranging: boolean) {
  const count = useRef(0);
  const [isBare, setIsBare] = useState(false);
  const [claim] = useState<TileClaim>(() => () => {
    count.current += 1;
    setIsBare(false);
    return () => {
      count.current -= 1;
      if (count.current === 0) setIsBare(true);
    };
  });
  // After the children's own effects, so a Tile already drawn has claimed.
  useLayoutEffect(() => {
    setIsBare(isArranging && count.current === 0);
  }, [isArranging]);
  return { isBare: isArranging && isBare, claim: isArranging ? claim : undefined };
}

/**
What a board draws in one of its places: the widget's own, given the place's
shape (`TileFrameContext`). While arranging, a widget that draws no Tile (it is
waiting, has failed, is locked or has nothing to show) is given a plain one
named for it, so it can be picked, moved, sized and taken off like any other:
the board draws the pick around whatever a widget draws, in every state. With
Arrange off the tree is exactly the widget's own.
*/
export function PlacedTile({
  isArranging,
  place,
  name,
  children,
}: {
  isArranging: boolean;
  place: TileFrame;
  name: string;
  children: ReactNode;
}) {
  const claims = useTileClaims(isArranging);
  if (!claims.isBare) {
    return (
      <TileClaimContext value={claims.claim}>
        <TileFrameContext value={place}>{children}</TileFrameContext>
      </TileClaimContext>
    );
  }
  return (
    <TileFrameContext value={place}>
      <Tile label={name}>
        <TileClaimContext value={claims.claim}>{children}</TileClaimContext>
      </Tile>
    </TileFrameContext>
  );
}
