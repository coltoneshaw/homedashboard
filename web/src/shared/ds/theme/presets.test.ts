import { readFileSync } from 'node:fs';
import path from 'node:path';
import { DEFAULT_THEME } from '@mantine/core';
import { describe, expect, it } from 'vitest';
import type { MantineTheme } from '@mantine/core';
import { wallVariables } from './wallVariables';
import { presetOfLook } from './customPreset';
import { lookColors, shadesOf } from './lookColors';
import { dateBandOf, everyday, presetOf, presets } from './presets';
import { ACTIVE_SHADE, chalk, coral, FILL_SHADE, personColours, sun, surfaces } from './tokens';

/**
A theme a parent made, from colors of each list they are offered:
held to every rule a preset is.
*/
const made = presetOfLook(
  {
    ground: lookColors.ground[0].value,
    primary: [...shadesOf(lookColors.primary[1].value)],
    accent: [...shadesOf(lookColors.accent[1].value)],
    active: [...shadesOf(lookColors.active[0].value)],
    banner: { fill: [...shadesOf(lookColors.banner[1].value)], greeting: 'Hello' },
    decoration: 'lights',
  },
  { key: 'custom-1', name: 'Made by a parent' },
);
if (!made) throw new Error('the made theme is not whole');
const checked = [...presets, made];

/**
The relative luminance of a #rrggbb color, as WCAG defines it.
*/
function luminance(hex: string): number {
  const channel = (at: number) => {
    const value = Number.parseInt(hex.slice(at, at + 2), 16) / 255;
    return value <= 0.03928 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  };
  return 0.2126 * channel(1) + 0.7152 * channel(3) + 0.0722 * channel(5);
}

function contrast(one: string, other: string): number {
  const light = Math.max(luminance(one), luminance(other));
  const dark = Math.min(luminance(one), luminance(other));
  return (light + 0.05) / (dark + 0.05);
}

/**
Where a #rrggbb color sits on the color wheel, 0 to 360: red is 0, yellow 60, green 120.
*/
function hue(hex: string): number {
  const [red = 0, green = 0, blue = 0] = [1, 3, 5].map(
    (at) => Number.parseInt(hex.slice(at, at + 2), 16) / 255,
  );
  const most = Math.max(red, green, blue);
  const spread = most - Math.min(red, green, blue);
  if (spread === 0) return 0;
  if (most === red) return (60 * ((green - blue) / spread) + 360) % 360;
  return most === green ? 60 * ((blue - red) / spread) + 120 : 60 * ((red - green) / spread) + 240;
}

/**
How far apart two colors are round the wheel, 0 to 180.
*/
function apart(one: string, other: string): number {
  const between = Math.abs(hue(one) - hue(other));
  return Math.min(between, 360 - between);
}

/**
The color of a tuple that things are filled with.
*/
const fill = (tuple: readonly string[]) => tuple[FILL_SHADE] ?? '';

/**
What WCAG asks of body text. The wall is read from across a room, so
nothing a preset can change may fall under it.
*/
const READABLE = 4.5;

/**
How far round the color wheel two colors must be to say different things, in degrees.
*/
const APART = 60;

describe('presets', () => {
  it('are named by unique keys, Everyday first', () => {
    const keys = presets.map((preset) => preset.key);
    expect(new Set(keys).size).toBe(keys.length);
    expect(keys[0]).toBe(everyday.key);
    for (const key of keys) expect(key).toMatch(/^[a-z][a-z0-9-]*$/);
  });

  it('always resolve to a theme', () => {
    expect(presetOf('christmas').name).toBe('Christmas');
    expect(presetOf('retired-theme')).toBe(everyday);
    expect(presetOf(undefined)).toBe(everyday);
  });

  it.each(checked.map((preset) => [preset.name, preset] as const))(
    '%s is whole: ten shades of every color, as hex',
    (_name, preset) => {
      const tuples = [
        preset.primary,
        preset.accent,
        preset.active,
        ...(preset.banner ? [preset.banner.fill] : []),
      ];
      for (const tuple of tuples) {
        expect(tuple).toHaveLength(10);
        for (const shade of tuple) expect(shade).toMatch(/^#[0-9a-f]{6}$/);
      }
      expect(preset.ground).toMatch(/^#[0-9a-f]{6}$/);
    },
  );

  it.each(checked.map((preset) => [preset.name, preset] as const))(
    '%s says "on" in a color that says nothing else',
    (_name, preset) => {
      // Red is urgent and remove, coral wants attention, yellow is the whole
      // family. What is on is none of them, in either scheme, or a lit icon
      // would read as a warning.
      const taken = [DEFAULT_THEME.colors.red, coral, sun, preset.accent];
      for (const scheme of ['light', 'dark'] as const) {
        const on = preset.active[ACTIVE_SHADE[scheme]];
        for (const tuple of taken) expect(apart(on, fill(tuple))).toBeGreaterThan(APART);
      }
    },
  );

  it.each(checked.map((preset) => [preset.name, preset] as const))(
    '%s can be read: every color it changes keeps its text legible',
    (_name, preset) => {
      // What is on is seen on the page and on a card, in both schemes, and is nobody's color.
      const on = preset.active[ACTIVE_SHADE.light];
      const onDark = preset.active[ACTIVE_SHADE.dark];
      expect(contrast(on, preset.ground)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(on, surfaces.light.surface)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(onDark, surfaces.dark.surface)).toBeGreaterThanOrEqual(READABLE);
      expect(personColours.map((color) => color.value)).not.toContain(on);
      // Text and dimmed text on the page.
      expect(contrast(surfaces.light.text, preset.ground)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(surfaces.light.dimmed, preset.ground)).toBeGreaterThanOrEqual(READABLE);
      // What is written on a dark surface and a filled button.
      expect(contrast(chalk[0], fill(preset.primary))).toBeGreaterThanOrEqual(READABLE);
      // What is written on the family color.
      expect(contrast(surfaces.onFill, fill(preset.accent))).toBeGreaterThanOrEqual(READABLE);
      // A date that matters, written on its pale band, in both schemes.
      const band = dateBandOf(preset);
      expect(contrast(surfaces.light.text, band.light)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(surfaces.dark.text, band.dark)).toBeGreaterThanOrEqual(READABLE);
      // The banner's greeting, in whichever of white and ink the theme picks.
      const banner = fill(preset.banner?.fill ?? preset.primary);
      expect(
        Math.max(contrast(chalk[0], banner), contrast(surfaces.onFill, banner)),
      ).toBeGreaterThanOrEqual(READABLE);
    },
  );
});

describe('the family dot', () => {
  // A light family tile marks itself with a dot: the family's fill, drawn with a
  // ring in the scheme's text color, like a person's face. The yellow alone is
  // too pale on a light tile, so the ring is what shows (3:1, a mark not text).
  const MARK = 3;
  it.each(
    checked.flatMap((preset) =>
      (['light', 'dark'] as const).map((scheme) => [preset.name, scheme, preset] as const),
    ),
  )('%s: the family dot shows on the tile surface in %s', (_name, scheme, preset) => {
    const ring = surfaces[scheme].text;
    expect(contrast(ring, surfaces[scheme].surface)).toBeGreaterThanOrEqual(MARK);
    // The fill is the family's yellow: on a dark tile it shows by itself too.
    if (scheme === 'dark') {
      expect(contrast(fill(preset.accent), surfaces.dark.surface)).toBeGreaterThanOrEqual(MARK);
    }
  });
});

describe('the bars of a history', () => {
  // A past bar is the text color mixed into the tile, and its height is the
  // number, so it holds 3:1 against every tile it can stand on, in each scheme:
  // the plain tile, a person's color and the family's yellow. The zero line is
  // the same fill. The latest bar is the active color and stays louder.
  const MARK = 3;
  const barStyles = readFileSync(
    path.join(process.cwd(), 'src/shared/ds/progress/ValueBars.module.css'),
    'utf8',
  );
  const share = Number(/color-mix\(in srgb, currentcolor (\d+)%/.exec(barStyles)?.[1]);

  function mixed(text: string, behind: string): string {
    const part = (at: number) => {
      const one = Number.parseInt(text.slice(at, at + 2), 16);
      const two = Number.parseInt(behind.slice(at, at + 2), 16);
      return Math.round((one * share + two * (100 - share)) / 100)
        .toString(16)
        .padStart(2, '0');
    };
    return `#${part(1)}${part(3)}${part(5)}`;
  }

  it('is a share of the text color the stylesheet states', () => {
    expect(share).toBeGreaterThan(0);
  });

  it.each(
    checked.flatMap((preset) =>
      (['light', 'dark'] as const).map((scheme) => [preset.name, scheme, preset] as const),
    ),
  )('%s: past bars and the zero line show on every tile in %s', (_name, scheme, preset) => {
    // The bar mixes the tile's own text color: the scheme's on the plain tile, the ink on a color.
    const { text, surface } = surfaces[scheme];
    const tiles = [
      [text, surface],
      ...[fill(preset.accent), ...personColours.map((color) => color.value)].map(
        (tile) => [surfaces.onFill, tile] as const,
      ),
    ] as const;
    for (const [ink, tile] of tiles) {
      expect(contrast(mixed(ink, tile), tile)).toBeGreaterThanOrEqual(MARK);
    }
  });
});

/*
Words in the attention tone, on every surface a Text can sit on: the page and
a card in each scheme, the yellow tile, a person's tile color, and the dark
tiles. Each pairs the word color the surface's text takes (see Paper.module.css)
with what it sits on.
*/
describe('attention words', () => {
  const { light, dark, attention } = surfaces;
  const rows = checked.flatMap((preset) => {
    const primary = fill(preset.primary);
    return [
      ['page', attention.light, preset.ground],
      ['card', attention.light, light.surface],
      ['finished card', attention.light, light.done.surface],
      ['yellow tile', attention.onFill, fill(sun)],
      ...personColours.map((color) => [`${color.name} tile`, attention.onFill, color.value]),
      ['dark tile', attention.onNight, primary],
      ['night tile', attention.onNight, surfaces.night],
      ['dark page', attention.dark, dark.ground],
      ['dark card', attention.dark, dark.surface],
      ['dark lane', attention.dark, dark.lane],
      ['dark finished card', attention.dark, dark.done.surface],
      ['dark contrast tile', attention.onNight, dark.contrast],
    ].map(([surface = '', word = '', ground = '']) => ({
      preset: preset.name,
      surface,
      word,
      ground,
    }));
  });

  it.each(rows)('$preset: attention words on the $surface read', ({ word, ground }) => {
    expect(contrast(word, ground)).toBeGreaterThanOrEqual(READABLE);
  });
});

describe('finished things', () => {
  it.each([
    ['light', surfaces.light],
    ['dark', surfaces.dark],
  ] as const)(
    'a done row keeps its text legible and sits apart from an open one in %s',
    (_name, scheme) => {
      expect(contrast(scheme.done.text, scheme.done.surface)).toBeGreaterThanOrEqual(READABLE);
      expect(scheme.done.surface).not.toBe(scheme.surface);
      expect(scheme.done.text).not.toBe(scheme.text);
      // It steps back: its words are quieter than an open row's.
      expect(contrast(scheme.done.text, scheme.done.surface)).toBeLessThan(
        contrast(scheme.text, scheme.surface),
      );
    },
  );
});

describe('daylight bar colors', () => {
  it.each(checked.map((preset) => [preset.name, preset] as const))(
    '%s resolves a night and a day color in both schemes',
    (_name, preset) => {
      const resolved = wallVariables({ other: { preset } } as unknown as MantineTheme);
      for (const scheme of ['light', 'dark'] as const) {
        for (const name of ['--wall-daylight-night', '--wall-daylight-day'] as const) {
          expect(resolved[scheme][name]).toMatch(/^#[0-9a-f]{6}$/);
        }
        expect(resolved[scheme]['--wall-daylight-night']).not.toBe(
          resolved[scheme]['--wall-daylight-day'],
        );
      }
    },
  );
});
