import { describe, expect, it } from 'vitest';
import type { MantineTheme } from '@mantine/core';
import { presetOfLook } from './customPreset';
import { isLegibleAt, SHADE_LEAST, shadeOver } from './shade';
import { presets } from './presets';
import { chalk, ink, sun, surfaces } from './tokens';
import { wallVariables } from './wallVariables';

// A theme a parent made with a pale page color as its dark surface: the shade must still hold.
const pale = presetOfLook(
  {
    ground: '#fdfcf7',
    primary: [...sun],
    accent: [...sun],
    active: [...sun],
    decoration: 'none',
  },
  { key: 'pale', name: 'Pale' },
);
if (!pale) throw new Error('shade.test: the pale theme did not build');

const PERCENT = /^color-mix\(in srgb, (#[\da-f]{6}) (\d+)%, transparent\)$/;

describe('the shade under words on a picture', () => {
  it.each([...presets, pale].map((preset) => [preset.name, preset] as const))(
    '%s keeps its words legible over any picture, in both schemes',
    (_name, preset) => {
      const resolved = wallVariables({ other: { preset } } as unknown as MantineTheme);
      for (const scheme of ['light', 'dark'] as const) {
        const words = [
          resolved[scheme]['--wall-on-contrast'] ?? '',
          resolved[scheme]['--wall-on-contrast-dimmed'] ?? '',
          surfaces.attention.onNight,
        ];
        const [, color = '', strength] = PERCENT.exec(resolved[scheme]['--wall-shade'] ?? '') ?? [];
        expect(color).toMatch(/^#[\da-f]{6}$/);
        expect(Number(strength)).toBeGreaterThanOrEqual(SHADE_LEAST);
        expect(isLegibleAt(color, Number(strength), words)).toBe(true);
      }
    },
  );

  it.each([
    ['a dark surface takes the least shade', ink[9], [chalk[0]], ink[9], SHADE_LEAST],
    ['a pale surface falls back to night', sun[3], [chalk[0]], surfaces.night, SHADE_LEAST],
  ])('%s', (_name, surface, words, color, strength) => {
    const shade = shadeOver(surface, words);
    expect(shade.color).toBe(color);
    expect(shade.strength).toBeGreaterThanOrEqual(strength);
    expect(isLegibleAt(shade.color, shade.strength, words)).toBe(true);
  });
});
