import { useFrame } from './frame';
import type { Metric } from './metric';
import { useRegistry } from './registry';

/**
The numbers a tile on this board may be linked to: every one the modules
publish, less those for the parents alone on a board that is not theirs.
These are still the sample numbers the screens were drafted with. Once a
module serves its numbers, the server leaves out what the viewer may not see
(`kit.Sees`), by the rules the parents set in Admin, and this has nothing
left to decide.
*/
export function useFollowable(): readonly Metric[] {
  const { metrics } = useRegistry();
  const isParentsBoard = useFrame()?.isParentsBoard === true;
  return metrics.filter((metric) => metric.isParentsOnly !== true || isParentsBoard);
}

/**
The number a tile follows, by the id kept in its settings: what a `follow`
field stored. Undefined when the tile follows nothing, when what it
followed has gone (its module is off, the pot was closed), or when it is
for the parents alone and this board is not theirs; the tile then shows
what it would by hand.
*/
export function useFollowed(id: string): Metric | undefined {
  const metrics = useFollowable();
  return id === '' ? undefined : metrics.find((metric) => metric.id === id);
}
