import {
  Autocomplete,
  ActionIcon,
  Avatar,
  Badge,
  Button,
  Checkbox,
  ColorSwatch,
  createTheme,
  defaultVariantColorsResolver,
  Indicator,
  Input,
  Menu,
  Modal,
  Paper,
  Pill,
  Select,
  Progress,
  rem,
  Switch,
  Text,
  virtualColor,
} from '@mantine/core';
import type { MantineThemeOverride, VariantColorsResolver } from '@mantine/core';
import { DayView, MonthView } from '@mantine/schedule';
import { pick } from '../internal/pick';
import avatarClasses from './components/Avatar.module.css';
import badgeClasses from './components/Badge.module.css';
import buttonClasses from './components/Button.module.css';
import colorSwatchClasses from './components/ColorSwatch.module.css';
import dayViewClasses from './components/DayView.module.css';
import monthViewClasses from './components/MonthView.module.css';
import paperClasses from './components/Paper.module.css';
import progressClasses from './components/Progress.module.css';
import textClasses from './components/Text.module.css';
import tickCardClasses from './components/TickCard.module.css';
import tickIndicatorClasses from './components/TickIndicator.module.css';
import { CLOSE_LABEL, touchClasses } from './touchClasses';
import type { WallPreset } from './presets';
import {
  borderPx,
  chalk,
  controlPx,
  schedulePx,
  coral,
  FILL_SHADE,
  fonts,
  headingPx,
  ink,
  radiusPx,
  shadowPx,
  spacingPx,
  textPx,
} from './tokens';

type ThreeSizes = 'sm' | 'md' | 'lg';

/**
Every component has three sizes. Mantine's xs and xl fold into the nearest one.
*/
function threeSizes(size: unknown): ThreeSizes {
  if (size === 'xs' || size === 'sm') return 'sm';
  if (size === 'lg' || size === 'xl') return 'lg';
  return 'md';
}

function remScale<Key extends string>(px: Record<Key, number>): Record<Key, string> {
  const scale = {} as Record<Key, string>;
  for (const key of Object.keys(px) as Key[]) scale[key] = rem(px[key]);
  return scale;
}

// Real px, not rem: the wall raises the root font size and a hairline must stay one pixel.
const outline = `${borderPx}px solid var(--wall-border)`;
const hardShadow = (px: number) => `${rem(px)} ${rem(px)} 0 var(--wall-shadow)`;

/**
The primary color is dark in the light scheme and light in the dark one, so
what is written on it has to flip too. Mantine cannot work that out for a
virtual color, so the text color is a variable the scheme sets.
*/
const variantColors: VariantColorsResolver = (input) => {
  const resolved = defaultVariantColorsResolver(input);
  const isPrimary = input.color === undefined || input.color === 'primary';
  return isPrimary && input.variant === 'filled'
    ? { ...resolved, color: 'var(--wall-on-primary)', hoverColor: 'var(--wall-on-primary)' }
    : resolved;
};

/**
The wall's Mantine theme for one preset. This is the only source of the wall's
look: components are Mantine components configured here, and a preset changes
colors by changing the tuples this function hands to the theme engine.
*/
export function createWallTheme(preset: WallPreset): MantineThemeOverride {
  return createTheme({
    other: { preset },
    colors: {
      ink,
      chalk,
      coral,
      sun: preset.accent,
      brand: preset.primary,
      banner: preset.banner?.fill ?? preset.primary,
      // Filled things are dark on a light wall and light on a dark one.
      primary: virtualColor({ name: 'primary', light: 'brand', dark: 'chalk' }),
    },
    primaryColor: 'primary',
    primaryShade: FILL_SHADE,
    black: ink[FILL_SHADE],
    autoContrast: true,
    variantColorResolver: variantColors,
    fontFamily: fonts.text,
    fontSizes: remScale(textPx),
    // Read from across the room: the lightest text on the wall is semi-bold.
    fontWeights: { regular: '600', medium: '700', bold: '800' },
    lineHeights: { xs: '1.3', sm: '1.3', md: '1.35', lg: '1.3', xl: '1.25' },
    headings: {
      fontFamily: fonts.display,
      fontWeight: '600',
      sizes: {
        h1: { fontSize: rem(headingPx.h1), lineHeight: '1' },
        h2: { fontSize: rem(headingPx.h2), lineHeight: '1.1' },
        h3: { fontSize: rem(headingPx.h3), lineHeight: '1.15' },
        h4: { fontSize: rem(headingPx.h4), lineHeight: '1.2' },
        h5: { fontSize: rem(headingPx.h5), lineHeight: '1.25' },
        h6: { fontSize: rem(headingPx.h6), lineHeight: '1.3' },
      },
    },
    spacing: remScale(spacingPx),
    radius: remScale(radiusPx),
    defaultRadius: 'md',
    shadows: {
      xs: hardShadow(shadowPx.sm),
      sm: hardShadow(shadowPx.sm),
      md: hardShadow(shadowPx.md),
      lg: hardShadow(shadowPx.md),
      xl: hardShadow(shadowPx.md),
    },
    cursorType: 'pointer',
    components: {
      Paper: Paper.extend({
        defaultProps: { radius: 'lg', variant: 'surface' },
        classNames: paperClasses,
        // The shadow variable is inherited, so a Paper inside a shadowed Paper
        // would get one too. A Paper has a shadow only when it asks for one.
        vars: (_theme, properties) => ({
          root: properties.shadow ? {} : { '--paper-shadow': 'none' },
        }),
      }),
      Text: Text.extend({ classNames: textClasses }),
      Button: Button.extend({
        defaultProps: { radius: 'xl', size: 'md' },
        classNames: {
          root: `${pick(buttonClasses, 'root')} ${touchClasses.button.root}`,
        },
        vars: (theme, properties) => {
          const size = controlPx.button[threeSizes(properties.size)];
          return {
            root: {
              '--button-height': rem(size.height),
              '--button-padding-x': rem(size.paddingX),
              '--button-fz': theme.fontSizes[size.text],
              '--button-bd': outline,
            },
          };
        },
      }),
      ActionIcon: ActionIcon.extend({
        defaultProps: { radius: 'xl', size: 'md' },
        classNames: touchClasses.actionIcon,
        // A size given as a CSS length of its own (a touch-sized IconButton's
        // var(--wall-touch)) is kept; a named size is one of the three.
        vars: (_theme, properties) => ({
          root: {
            '--ai-size':
              typeof properties.size === 'string' && properties.size.startsWith('var(')
                ? properties.size
                : rem(controlPx.button[threeSizes(properties.size)].height),
          },
        }),
      }),
      Input: Input.extend({ classNames: touchClasses.input }),
      Select: Select.extend({ classNames: touchClasses.combobox }),
      Autocomplete: Autocomplete.extend({ classNames: touchClasses.combobox }),
      Pill: Pill.extend({ classNames: touchClasses.pill }),
      Switch: Switch.extend({ classNames: touchClasses.switch }),
      Checkbox: Checkbox.extend({ classNames: touchClasses.checkbox }),
      Menu: Menu.extend({ classNames: touchClasses.menu }),
      Badge: Badge.extend({
        defaultProps: { radius: 'xl', size: 'md' },
        classNames: badgeClasses,
        vars: (theme, properties) => {
          const size = controlPx.badge[threeSizes(properties.size)];
          return {
            root: {
              '--badge-height': rem(size.height),
              '--badge-padding-x': rem(size.paddingX),
              '--badge-fz': theme.fontSizes[size.text],
              '--badge-bd': outline,
              ...(!properties.color &&
                (properties.variant ?? 'filled') === 'filled' && {
                  '--badge-color': 'var(--wall-on-primary)',
                }),
            },
          };
        },
      }),
      Avatar: Avatar.extend({
        defaultProps: { radius: 'xl', size: 'md', variant: 'filled' },
        classNames: avatarClasses,
        vars: (_theme, properties) => {
          const size = properties.size === 'xl' ? 'xl' : threeSizes(properties.size);
          return { root: { '--avatar-size': rem(controlPx.avatar[size]), '--avatar-bd': outline } };
        },
      }),
      Indicator: Indicator.extend({
        defaultProps: { size: controlPx.badge.sm.height, offset: spacingPx.xs },
        vars: (_theme, properties) => ({
          root: properties.color ? {} : { '--indicator-text-color': 'var(--wall-on-primary)' },
        }),
      }),
      CheckboxCard: Checkbox.Card.extend({
        defaultProps: { radius: 'md', withBorder: false },
        classNames: tickCardClasses,
      }),
      CheckboxIndicator: Checkbox.Indicator.extend({
        defaultProps: { radius: 'xl', size: 'md' },
        classNames: tickIndicatorClasses,
        vars: (_theme, properties) => ({
          indicator: {
            '--checkbox-size': rem(controlPx.tick[threeSizes(properties.size)]),
            ...(!properties.color && { '--checkbox-icon-color': 'var(--wall-on-primary)' }),
          },
        }),
      }),
      Progress: Progress.extend({
        defaultProps: { radius: 'xl', size: 'md' },
        classNames: progressClasses,
        vars: (_theme, properties) => ({
          root: {
            '--progress-size':
              properties.size === 'thick'
                ? 'var(--wall-bar-thick)'
                : `${controlPx.progress[threeSizes(properties.size)]}px`,
          },
        }),
      }),
      DayView: DayView.extend({
        defaultProps: {
          radius: 'sm',
          slotHeight: rem(schedulePx.hour),
          intervalMinutes: 60,
          withHeader: false,
          withAllDaySlot: false,
          withCurrentTimeBubble: false,
          mode: 'static',
        },
        classNames: dayViewClasses,
      }),
      MonthView: MonthView.extend({
        defaultProps: {
          radius: 'sm',
          firstDayOfWeek: 1,
          withHeader: false,
          mode: 'static',
          weekdayFormat: 'ddd',
          consistentWeeks: false,
          // No weekend color: red on the wall means something needs attention.
          weekendDays: [],
        },
        classNames: monthViewClasses,
      }),
      ColorSwatch: ColorSwatch.extend({
        defaultProps: { size: 'var(--mantine-spacing-md)', withShadow: false },
        classNames: colorSwatchClasses,
      }),
      Modal: Modal.extend({
        defaultProps: {
          radius: 'lg',
          centered: true,
          shadow: 'md',
          closeButtonProps: { 'aria-label': CLOSE_LABEL },
        },
        classNames: touchClasses.modal,
      }),
    },
  });
}
