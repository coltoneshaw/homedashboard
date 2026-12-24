import { describe, expect, it } from 'vitest';
import { lookColors, shadesOf } from './lookColors';
import { FILL_SHADE, personColours, surfaces } from './tokens';

/**
The rules the server holds a custom theme to (internal/themes/legible.go),
written once here for one color at a time: a color a parent is offered must
pass its own, whatever else they pick.
*/
const READABLE = 4.5;
const APART = 60;
const attentionOn = '#a8412a';
const attentionDim = '#ffad9a';
const darkSurface = '#23222c';
const nightLight = '#d6d3e6';
const fills = { red: '#ff6b6b', coral: '#ff8a70', yellow: '#ffe37a' };

function channel(hex: string, at: number): number {
  return Number.parseInt(hex.slice(at, at + 2), 16);
}

function luminance(hex: string): number {
  const linear = (at: number) => {
    const value = channel(hex, at) / 255;
    return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * linear(1) + 0.7152 * linear(3) + 0.0722 * linear(5);
}

function contrast(one: string, other: string): number {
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

function apart(one: string, other: string): number {
  const between = Math.abs(hue(one) - hue(other));
  return Math.min(between, 360 - between);
}

function over(top: string, under: string, strength: number): string {
  return `#${[1, 3, 5]
    .map((at) =>
      Math.round(channel(top, at) * strength + channel(under, at) * (1 - strength))
        .toString(16)
        .padStart(2, '0'),
    )
    .join('')}`;
}

const { text, dimmed, surface } = surfaces.light;
const dark = surfaces.dark;

describe('shadesOf', () => {
  it('makes ten shades, palest first, with the pick at the fill shade', () => {
    const shades = shadesOf('#2b3a67');
    expect(shades).toHaveLength(10);
    expect(shades[FILL_SHADE]).toBe('#2b3a67');
    expect(luminance(shades[0])).toBeGreaterThan(luminance(shades[9]));
    expect(shades.every((shade) => /^#[\da-f]{6}$/.test(shade))).toBe(true);
  });
});

describe('the colors a parent is offered', () => {
  it.each(lookColors.ground.map((color) => [color.name, color.value] as const))(
    'the page color %s keeps words readable',
    (_name, ground) => {
      for (const words of [text, dimmed, attentionOn]) {
        expect(contrast(words, ground)).toBeGreaterThanOrEqual(READABLE);
      }
    },
  );

  it.each(lookColors.primary.map((color) => [color.name, color.value] as const))(
    'the primary color %s holds white and attention words',
    (_name, pick) => {
      expect(contrast('#ffffff', pick)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(attentionDim, pick)).toBeGreaterThanOrEqual(READABLE);
      expect(pick).not.toBe(nightLight);
    },
  );

  it.each(lookColors.accent.map((color) => [color.name, color.value] as const))(
    'the accent color %s holds dark words, also on a date that matters',
    (_name, pick) => {
      const shades = shadesOf(pick);
      expect(contrast(surfaces.onFill, pick)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(text, shades[0])).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(dark.text, over(shades[6], darkSurface, 0.2))).toBeGreaterThanOrEqual(
        READABLE,
      );
    },
  );

  it.each(lookColors.active.map((color) => [color.name, color.value] as const))(
    'the active color %s reads on the page and a card, and is not red, coral or yellow',
    (_name, pick) => {
      const shades = shadesOf(pick);
      const on = shades[8];
      const onDark = shades[3];
      for (const ground of lookColors.ground) {
        expect(contrast(on, ground.value)).toBeGreaterThanOrEqual(READABLE);
      }
      expect(contrast(on, surface)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(onDark, darkSurface)).toBeGreaterThanOrEqual(READABLE);
      expect(personColours.map((colour) => colour.value)).not.toContain(on);
      for (const shade of [on, onDark]) {
        for (const taken of Object.values(fills)) {
          expect(apart(shade, taken)).toBeGreaterThan(APART);
        }
      }
    },
  );

  it.each(lookColors.banner.map((color) => [color.name, color.value] as const))(
    'the banner color %s holds a greeting',
    (_name, pick) => {
      expect(
        Math.max(contrast('#ffffff', pick), contrast(surfaces.onFill, pick)),
      ).toBeGreaterThanOrEqual(READABLE);
    },
  );
});
