import type { TileSize } from '@/shared/ds';
import { useFamily, useFrame } from '@/shared/board';
import { useChoresBoard } from '../api/useChoresBoard';

/**
The shape of the tile being drawn: what a view is chosen by. A tile drawn outside a board is a whole one.
*/
export function useTileSize(): TileSize {
  return useFrame()?.placement.size ?? '2x2';
}

/**
The person a board is for, the chores board and the shape of the tile being drawn. A board that is nobody's has no person.
*/
export function useMine() {
  const personId = useFrame()?.personId;
  const { people } = useFamily();
  const query = useChoresBoard();
  return {
    query,
    personId,
    who: people.find((person) => person.id === personId),
    size: useTileSize(),
  };
}
