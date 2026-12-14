import { useSearchParams } from 'react-router';
import type { Session } from '@/lib/wire';
import { useSession } from '@/shared/session/useSession';
import { useViewport } from './useViewport';

/**
`canvas` is the 2560 x 1440 board scaled to fit, for the wall. `stack` is
normal document flow, for phones and laptops.
*/
export type WallMode = 'canvas' | 'stack';

interface WallModeInput {
  layoutMode: Session['layoutMode'];
  /**
  The `?layout=` value, if any.
  */
  query: string | null;
  width: number;
  height: number;
}

/**
The device's own setting when it has one; else a `?layout=` in the address;
else the canvas on a screen at least 1900 CSS px wide and 3:2 or wider, and
stacked on anything smaller or taller.
*/
export function chooseWallMode({ layoutMode, query, width, height }: WallModeInput): WallMode {
  if (layoutMode !== 'auto') return layoutMode;
  if (query === 'canvas' || query === 'stack') return query;
  return width >= 1900 && width / height >= 1.5 ? 'canvas' : 'stack';
}

/**
How the wall lays out on this screen. Only screen-level layout reads this, and
only through the `data-wall-mode` attribute `WallCanvas` sets; components never
do.
*/
export function useWallMode(): WallMode {
  const { layoutMode } = useSession();
  const [search] = useSearchParams();
  const { width, height } = useViewport();
  return chooseWallMode({ layoutMode, query: search.get('layout'), width, height });
}
