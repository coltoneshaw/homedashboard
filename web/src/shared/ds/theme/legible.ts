import type { ThemeLook } from '@/lib/wire';
import {
  ACTIVE_SHADE,
  FILL_SHADE,
  chalk,
  coral,
  daylightNight,
  personColours,
  sun,
  surfaces,
} from './tokens';

/**
The rules the server holds a custom theme to (internal/themes/legible.go), so
a parent is warned of a look it would refuse before they save it. The server
has the last word: a test holds both to the same cases.
*/
export const READABLE = 4.5;
const APART = 60;
const RED_FILL = '#ff6b6b';

function channel(hex: string, at: number): number {
  return Number.parseInt(hex.slice(at, at + 2), 16);
}

export function luminance(hex: string): number {
  const linear = (at: number) => {
    const value = channel(hex, at) / 255;
    return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * linear(1) + 0.7152 * linear(3) + 0.0722 * linear(5);
}

/**
The contrast ratio of two #rrggbb colors, 1 to 21.
*/
export function contrast(one: string, other: string): number {
  const light = Math.max(luminance(one), luminance(other));
  const dark = Math.min(luminance(one), luminance(other));
  return (light + 0.05) / (dark + 0.05);
}

function hue(hex: string): number {
  const [red = 0, green = 0, blue = 0] = [1, 3, 5].map((at) => channel(hex, at) / 255);
  const most = Math.max(red, green, blue);
  const spread = most - Math.min(red, green, blue);
  if (spread === 0) return 0;
  if (most === red) return (60 * ((green - blue) / spread) + 360) % 360;
  if (most === green) return 60 * ((blue - red) / spread) + 120;
  return 60 * ((red - green) / spread) + 240;
}

/**
How far round the color wheel two colors are, 0 to 180.
*/
export function apart(one: string, other: string): number {
  const between = Math.abs(hue(one) - hue(other));
  return Math.min(between, 360 - between);
}

/**
One color laid over another at a strength from 0 to 1.
*/
export function over(top: string, under: string, strength: number): string {
  return `#${[1, 3, 5]
    .map((at) =>
      Math.round(channel(top, at) * strength + channel(under, at) * (1 - strength))
        .toString(16)
        .padStart(2, '0'),
    )
    .join('')}`;
}

const HEX = /^#[\da-f]{6}$/;

/**
What is wrong with the form of a look's colors, or "".
*/
function shapeOf(look: ThemeLook): string {
  if (!HEX.test(look.ground)) return 'The page color must be written #rrggbb.';
  const colors: [string, readonly string[] | undefined][] = [
    ['primary', look.primary],
    ['accent', look.accent],
    ['active', look.active],
    ['banner', look.banner?.fill],
  ];
  for (const [name, shades] of colors) {
    if (shades === undefined) continue;
    if (shades.length !== 10) return `The ${name} color needs ten shades.`;
    if (shades.some((shade) => !HEX.test(shade)))
      return `Every shade of the ${name} color must be written #rrggbb.`;
  }
  return '';
}

/**
The first pair of colors in a look that cannot be read, as a sentence for the
parent, or "" when the look is legible. The same sentences as the server's.
*/
export function illegible(look: ThemeLook): string {
  const shape = shapeOf(look);
  if (shape) return shape;
  const light = surfaces.light;
  const dark = surfaces.dark;
  const on = look.active[ACTIVE_SHADE.light] ?? '';
  const onDark = look.active[ACTIVE_SHADE.dark] ?? '';
  const primary = look.primary[FILL_SHADE] ?? '';
  const accent = look.accent[FILL_SHADE] ?? '';
  const banner = look.banner?.fill[FILL_SHADE] ?? primary;
  const pairs: [string, string, string][] = [
    ['The active color is too faint on the page.', on, look.ground],
    ['The active color is too faint on a card.', on, light.surface],
    ['The active color is too faint on a dark card.', onDark, dark.surface],
    ['Words are too faint on the page color.', light.text, look.ground],
    ['Quiet words are too faint on the page color.', light.dimmed, look.ground],
    ['White words are too faint on the primary color.', chalk[0], primary],
    ['Dark words are too faint on the accent color.', surfaces.onFill, accent],
    [
      'Words are too faint on the palest accent shade, where a date that matters sits.',
      light.text,
      look.accent[0] ?? '',
    ],
    [
      'Words are too faint on a date that matters in the dark scheme.',
      dark.text,
      over(look.accent[6] ?? '', dark.surface, 0.2),
    ],
    ['Attention words are too faint on the page color.', surfaces.attention.light, look.ground],
    ['Attention words are too faint on the primary color.', surfaces.attention.onNight, primary],
  ];
  for (const [say, text, ground] of pairs) {
    if (contrast(text, ground) < READABLE) return say;
  }
  if (Math.max(contrast(chalk[0], banner), contrast(surfaces.onFill, banner)) < READABLE)
    return 'The greeting cannot be read on the banner color.';
  if (personColours.some((person) => person.value === on))
    return "The active color is a person's color.";
  const taken: [string, string][] = [
    ['red', RED_FILL],
    ['coral', coral[FILL_SHADE]],
    ['yellow', sun[FILL_SHADE]],
    ['the accent color', accent],
  ];
  for (const shade of [on, onDark]) {
    for (const [name, color] of taken) {
      if (apart(shade, color) <= APART) return `The active color is too close to ${name}.`;
    }
  }
  return primary === daylightNight.light
    ? 'The primary color is the same as the night on the daylight bar.'
    : '';
}
