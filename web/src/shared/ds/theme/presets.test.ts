import { describe, expect, it } from 'vitest';
import { everyday, presetOf, presets } from './presets';
import { ACTIVE_SHADE, chalk, FILL_SHADE, personColours, surfaces } from './tokens';

/**
The relative luminance of a #rrggbb colour, as WCAG defines it.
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
The colour of a tuple that things are filled with.
*/
const fill = (tuple: readonly string[]) => tuple[FILL_SHADE] ?? '';

/**
What WCAG asks of body text. The wall is read from across a room, so
nothing a preset can change may fall under it.
*/
const READABLE = 4.5;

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

  it.each(presets.map((preset) => [preset.name, preset] as const))(
    '%s is whole: ten shades of every colour, as hex',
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

  it.each(presets.map((preset) => [preset.name, preset] as const))(
    '%s can be read: every colour it changes keeps its text legible',
    (_name, preset) => {
      // What is on is seen on the page and on a card, in both schemes, and is nobody's colour.
      const on = preset.active[ACTIVE_SHADE.light];
      const onDark = preset.active[ACTIVE_SHADE.dark];
      expect(contrast(on, preset.ground)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(on, surfaces.light.surface)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(onDark, surfaces.dark.surface)).toBeGreaterThanOrEqual(READABLE);
      expect(personColours.map((colour) => colour.value)).not.toContain(on);
      // Text and dimmed text on the page.
      expect(contrast(surfaces.light.text, preset.ground)).toBeGreaterThanOrEqual(READABLE);
      expect(contrast(surfaces.light.dimmed, preset.ground)).toBeGreaterThanOrEqual(READABLE);
      // What is written on a dark surface and a filled button.
      expect(contrast(chalk[0], fill(preset.primary))).toBeGreaterThanOrEqual(READABLE);
      // What is written on the family colour.
      expect(contrast(surfaces.onFill, fill(preset.accent))).toBeGreaterThanOrEqual(READABLE);
      // The banner's greeting, in whichever of white and ink the theme picks.
      const banner = fill(preset.banner?.fill ?? preset.primary);
      expect(
        Math.max(contrast(chalk[0], banner), contrast(surfaces.onFill, banner)),
      ).toBeGreaterThanOrEqual(READABLE);
    },
  );
});
