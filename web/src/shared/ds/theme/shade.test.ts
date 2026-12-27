import { describe, expect, it } from 'vitest';
import type { MantineTheme } from '@mantine/core';
import { themeLook } from '@/test/wireFixtures';
import { presetOfLook } from './customPreset';
import { isLegibleOn, shadeColor } from './shade';
import { presets } from './presets';
import { chalk, ink, sun, surfaces } from './tokens';
import { wallVariables } from './wallVariables';

// A theme a parent made with a pale page color as its dark surface: the shade must still hold.
const pale = presetOfLook(
  themeLook({
    ground: '#fdfcf7',
    primary: [...sun],
    accent: [...sun],
    active: [...sun],
    decoration: 'none',
  }),
  { key: 'pale', name: 'Pale' },
);
if (!pale) throw new Error('shade.test: the pale theme did not build');

describe('the shade under words on a picture', () => {
  it.each([...presets, pale].map((preset) => [preset.name, preset] as const))(
    '%s keeps its words legible on a solid shade, in both schemes',
    (_name, preset) => {
      const resolved = wallVariables({ other: { preset } } as unknown as MantineTheme);
      for (const scheme of ['light', 'dark'] as const) {
        const words = [
          resolved[scheme]['--wall-on-contrast'] ?? '',
          resolved[scheme]['--wall-on-contrast-dimmed'] ?? '',
          surfaces.attention.onNight,
        ];
        const shade = resolved[scheme]['--wall-shade'] ?? '';
        expect(shade).toMatch(/^#[\da-f]{6}$/i);
        expect(isLegibleOn(shade, words)).toBe(true);
      }
    },
  );

  it.each([
    ['a dark surface is the shade', ink[9], [chalk[0]], ink[9]],
    ['a pale surface falls back to night', sun[3], [chalk[0]], surfaces.night],
  ])('%s', (_name, surface, words, color) => {
    expect(shadeColor(surface, words)).toBe(color);
  });
});
