import { describe, expect, it } from 'vitest';
import type { Theme, ThemeLook } from '@/lib/wire';
import { theme, themeBanner, themeLook } from '@/test/wireFixtures';
import { presetOfTheme } from './customPreset';
import { lookColors, shadesOf } from './lookColors';
import { everyday, presets } from './presets';

const christmas = presets[1];

const whole: ThemeLook = themeLook({
  ground: lookColors.ground[0].value,
  primary: [...shadesOf(lookColors.primary[1].value)],
  accent: [...shadesOf(lookColors.accent[3].value)],
  active: [...shadesOf(lookColors.active[5].value)],
  decoration: 'none',
});

const custom = (look: ThemeLook | undefined, copiedFrom = 'christmas'): Theme =>
  theme({
    key: 'custom-1',
    isCustom: true,
    name: 'Ours',
    copiedFrom,
    ...(look && { look }),
  });

describe('presetOfTheme', () => {
  it('draws a preset by its key, and an unknown key as Everyday', () => {
    expect(presetOfTheme(theme({ key: 'christmas', isCustom: false }), 'christmas')).toBe(
      christmas,
    );
    expect(presetOfTheme(undefined, 'gone')).toBe(everyday);
  });

  it('draws a custom theme from its own look, under its own key and name', () => {
    const preset = presetOfTheme(custom(whole), 'custom-1');
    expect(preset).toMatchObject({ key: 'custom-1', name: 'Ours', ground: whole.ground });
    expect(preset.primary).toEqual(whole.primary);
  });

  it.each([
    ['no look', undefined],
    ['a ground that is not a color', { ...whole, ground: 'red' }],
    ['a color with nine shades', { ...whole, accent: whole.accent.slice(1) }],
    ['a shade that is not a color', { ...whole, active: [...whole.active.slice(1), 'nope'] }],
    ['a decoration it cannot draw', { ...whole, decoration: 'snow' as 'none' }],
    [
      'a banner without ten shades',
      { ...whole, banner: themeBanner({ fill: ['#ffffff'], greeting: 'Hi' }) },
    ],
  ])('draws the preset it was copied from when it has %s', (_name, look) => {
    expect(presetOfTheme(custom(look), 'custom-1')).toBe(christmas);
  });

  it('draws Everyday when it was copied from nothing this build knows', () => {
    expect(presetOfTheme(custom(undefined, 'gone'), 'custom-1')).toBe(everyday);
  });
});
