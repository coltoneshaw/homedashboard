import type { ReactNode } from 'react';
import { cssVariables } from '@/shared/wall/cssVariables';
import { cx } from '@/shared/wall/cx';
import classes from './Banner.module.css';
import type { WallTheme } from './themeContext';
import { useTheme } from './useTheme';

interface BannerProperties {
  /**
  `header` is the wall header, 96 high. `preview` is the sample in Admin, 84
  high with its text centred; it brings its own sizes, so it works outside the
  wall.
  */
  size: 'header' | 'preview';
  /**
  The theme to draw; the active one when left out.
  */
  theme?: WallTheme | undefined;
  children: ReactNode;
}

/**
A theme's banner: its fill and text colour, an ink border and the theme's hard
shadow. In the wall header a theme with no banner fill leaves the header plain;
the preview always draws a box, on the theme's ground when it has no banner.
*/
export function Banner({ size, theme: given, children }: BannerProperties) {
  const active = useTheme();
  const theme = given ?? active.theme;
  const isPreview = size === 'preview';
  const isFilled = theme.bannerBg !== null || isPreview;
  return (
    <div
      data-banner={isFilled ? 'filled' : 'plain'}
      className={cx(classes, 'root', size, isFilled && 'filled')}
      style={cssVariables({
        '--banner-bg': theme.bannerBg ?? (isPreview ? theme.ground : undefined),
        '--banner-text': isFilled ? theme.bannerText : undefined,
        // The preview shows the theme as it is. The header follows the wall,
        // where the dark scheme may have swapped the shadow.
        '--banner-shadow': isPreview ? theme.shadow : undefined,
      })}
    >
      {children}
    </div>
  );
}
