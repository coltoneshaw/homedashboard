import '@/shared/theme/tokens.css';
import type { ReactNode } from 'react';
import { useTheme } from '@/shared/theme/useTheme';
import { cssVariables } from '@/shared/wall/cssVariables';
import { cx } from '@/shared/wall/cx';
import classes from './WallCanvas.module.css';
import { useViewport } from './useViewport';
import { type WallMode, useWallMode } from './useWallMode';

const DESIGN_WIDTH = 2560;
const DESIGN_HEIGHT = 1440;

interface WallCanvasProperties {
  /**
  Forces a mode; tests and previews use it. Chosen by `useWallMode` otherwise.
  */
  mode?: WallMode | undefined;
  /**
  Drawn over the top edge: the theme's decoration.
  */
  decoration?: ReactNode;
  /**
  Drawn under the page: the dock.
  */
  dock?: ReactNode;
  /**
  The screen: its header, then its main region.
  */
  children: ReactNode;
}

/**
The wall root. It carries the tokens (`data-wall`), the layout mode
(`data-wall-mode`), the scheme (`data-scheme`) and the active theme's colours.

- canvas: a 2560 x 1440 frame with 44 px padding, scaled to fit and centred on
  the ground colour. The page never scrolls; a main region may, inside itself.
- stack: normal flow, at most 1100 px wide, the page scrolls and the dock is
  fixed to the bottom.

A screen renders its header (96 high) and then one main region. In canvas mode
the page area is a column with a 28 px gap, so the main region takes
`flex: 1; min-height: 0` and lays out the board's fixed sizes under
`[data-wall-mode='canvas']`, and a stacked grid under `[data-wall-mode='stack']`.
*/
export function WallCanvas({ mode, decoration, dock, children }: WallCanvasProperties) {
  const chosen = useWallMode();
  const { scheme, variables } = useTheme();
  const { width, height } = useViewport();
  const resolved = mode ?? chosen;
  const scale = Math.min(width / DESIGN_WIDTH, height / DESIGN_HEIGHT);

  return (
    <div
      data-wall=""
      data-wall-mode={resolved}
      data-scheme={scheme}
      className={cx(classes, 'root')}
      style={cssVariables(variables)}
    >
      <div
        className={cx(classes, 'frame')}
        style={
          resolved === 'canvas' ? { transform: `translate(-50%, -50%) scale(${scale})` } : undefined
        }
      >
        {decoration}
        <div className={cx(classes, 'page')}>{children}</div>
        {dock}
      </div>
    </div>
  );
}
