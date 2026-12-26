import { rem } from '@mantine/core';
import type { CSSVariablesResolver } from '@mantine/core';
import {
  ACTIVE_SHADE,
  arrangePx,
  barLinePx,
  barMaxPx,
  barThickPx,
  borderPx,
  markStrokePx,
  chalk,
  controlPx,
  daylightNight,
  FILL_SHADE,
  fonts,
  ink,
  rootFontSize,
  focusRingPx,
  softShadows,
  glassBlurPx,
  phoneTypePx,
  surfaces,
  todayMarkMaxPx,
  todayMarkThickPx,
  pressPx,
  touchPx,
  boardRowLeastPx,
} from './tokens';
import { dateBandOf } from './presets';
import { shadeColor } from './shade';

/**
Arranging's sizes and soft shadows, the same with a theme and without.
*/
const arranging = {
  '--wall-float-drawn': rem(arrangePx.drawn),
  '--wall-float-hit': rem(arrangePx.hit),
  // The gap between floats in a row: their hit areas meet and never overlap.
  '--wall-float-apart': rem(arrangePx.hit - arrangePx.drawn),
  '--wall-pick-ring': `${arrangePx.ring}px`,
  '--wall-pick-gap': `${arrangePx.ringGap}px`,
  '--wall-lift': rem(arrangePx.lift),
  '--wall-hairline': `${arrangePx.hairline}px`,
  '--wall-round': '999px',
  '--wall-soft-float': softShadows.float,
  '--wall-soft-lift': softShadows.lift,
  '--wall-soft-high': softShadows.high,
};

/**
The few variables Mantine has no slot for, plus the Mantine ones the wall
re-points (page background, text, the border of "default" controls). With the
Admin theme there is no preset and only `--wall-active` is added, so Admin stays stock.
*/
export const wallVariables: CSSVariablesResolver = (theme) => {
  const preset = theme.other.preset;
  // Admin has no theme: what is on is its own accent, under the same name.
  if (!preset) {
    return {
      variables: {
        '--wall-active': 'var(--mantine-primary-color-filled)',
        '--wall-border-width': `${borderPx}px`,
        '--wall-mark-stroke': rem(markStrokePx),
        '--wall-touch': rem(touchPx),
        '--wall-press': rem(pressPx),
        '--wall-row-least': rem(boardRowLeastPx),
        '--wall-focus-ring': rem(focusRingPx),
        ...arranging,
      },
      light: {},
      dark: {},
    };
  }
  const { light, dark } = surfaces;
  const dateBand = dateBandOf(preset);
  return {
    variables: {
      '--wall-root-font-size': rootFontSize,
      ...arranging,
      '--wall-border-width': `${borderPx}px`,
      '--wall-mark-stroke': rem(markStrokePx),
      // Real px, not rem: the wall raises the root font size and a bar must not grow with it.
      '--wall-bar-line': `${barLinePx}px`,
      '--wall-glass-blur': `${glassBlurPx}px`,
      '--wall-bar-sm': `${controlPx.progress.sm}px`,
      '--wall-bar-max': `${barMaxPx}px`,
      '--wall-today-max': `${todayMarkMaxPx}px`,
      '--wall-bar-thick': `${barThickPx}px`,
      '--wall-today-thick': `${todayMarkThickPx}px`,
      '--wall-touch': rem(touchPx),
      '--wall-press': rem(pressPx),
      '--wall-row-least': rem(boardRowLeastPx),
      '--wall-focus-ring': rem(focusRingPx),
      '--wall-type-page-title': rem(phoneTypePx.pageTitle),
      '--wall-type-item-name': rem(phoneTypePx.itemName),
      '--wall-type-big-number': rem(phoneTypePx.bigNumber),
      '--wall-type-body': rem(phoneTypePx.body),
      '--wall-type-label': rem(phoneTypePx.label),
      '--wall-on-fill': surfaces.onFill,
      '--wall-on-fill-dimmed': ink[4],
      '--wall-attention-on-fill': surfaces.attention.onFill,
      '--wall-attention-on-night': surfaces.attention.onNight,
      '--wall-on-fill-empty': chalk[0],
      '--wall-now': surfaces.now,
      '--wall-font-display': fonts.display,
    },
    light: {
      '--mantine-color-body': preset.ground,
      '--mantine-color-text': light.text,
      '--mantine-color-dimmed': light.dimmed,
      '--mantine-color-default': light.surface,
      '--mantine-color-default-color': light.text,
      '--mantine-color-default-border': light.border,
      '--wall-text': light.text,
      '--mantine-color-attention': surfaces.attention.light,
      '--wall-attention': surfaces.attention.light,
      '--wall-dimmed': light.dimmed,
      '--wall-done-surface': light.done.surface,
      '--wall-done-text': light.done.text,
      '--wall-surface': light.surface,
      '--wall-lane': preset.ground,
      '--wall-border': light.border,
      '--wall-contrast': preset.primary[FILL_SHADE],
      '--wall-on-contrast': chalk[0],
      '--wall-on-contrast-dimmed': ink[2],
      '--wall-shade': shadeColor(preset.primary[FILL_SHADE], [
        chalk[0],
        ink[2],
        surfaces.attention.onNight,
      ]),
      '--wall-night': surfaces.night,
      '--wall-on-night': dark.text,
      '--wall-on-night-dimmed': dark.dimmed,
      '--wall-shadow': preset.primary[FILL_SHADE],
      '--wall-on-primary': chalk[0],
      '--wall-mark': preset.primary[FILL_SHADE],
      '--wall-active': preset.active[ACTIVE_SHADE.light],
      '--wall-daylight-night': daylightNight.light,
      '--wall-daylight-day': preset.primary[FILL_SHADE],
      '--wall-date': dateBand.light,
    },
    dark: {
      '--mantine-color-body': dark.ground,
      '--mantine-color-text': dark.text,
      '--mantine-color-dimmed': dark.dimmed,
      '--mantine-color-default': dark.surface,
      '--mantine-color-default-color': dark.text,
      '--mantine-color-default-border': dark.border,
      '--wall-text': dark.text,
      '--mantine-color-attention': surfaces.attention.dark,
      '--wall-attention': surfaces.attention.dark,
      '--wall-dimmed': dark.dimmed,
      '--wall-done-surface': dark.done.surface,
      '--wall-done-text': dark.done.text,
      '--wall-surface': dark.surface,
      '--wall-lane': dark.lane,
      '--wall-border': dark.border,
      '--wall-contrast': dark.contrast,
      '--wall-on-contrast': dark.text,
      '--wall-on-contrast-dimmed': dark.dimmed,
      '--wall-shade': shadeColor(dark.contrast, [
        dark.text,
        dark.dimmed,
        surfaces.attention.onNight,
      ]),
      '--wall-night': surfaces.night,
      '--wall-on-night': dark.text,
      '--wall-on-night-dimmed': dark.dimmed,
      '--wall-shadow': dark.shadow,
      '--wall-on-primary': surfaces.onFill,
      '--wall-mark': chalk[FILL_SHADE],
      '--wall-active': preset.active[ACTIVE_SHADE.dark],
      '--wall-daylight-night': daylightNight.dark,
      '--wall-daylight-day': chalk[FILL_SHADE],
      '--wall-date': dateBand.dark,
    },
  };
};
