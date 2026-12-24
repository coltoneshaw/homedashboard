import type { MantineColorsTuple } from '@mantine/core';
import type { Theme, ThemeLook } from '@/lib/wire';
import { presetOf } from './presets';
import type { WallPreset } from './presets';

const HEX = /^#[\da-f]{6}$/;
const decorations = new Set<string>(['none', 'lights']);

function shadesOf(value: unknown): MantineColorsTuple | undefined {
  if (!Array.isArray(value) || value.length !== 10) return undefined;
  const shades: unknown[] = value;
  return shades.every((shade) => typeof shade === 'string' && HEX.test(shade))
    ? (shades as unknown as MantineColorsTuple)
    : undefined;
}

/**
A look as a wall preset, or nothing when it is not whole: a color that is not
#rrggbb, a color without ten shades, a decoration this build cannot draw.
*/
export function presetOfLook(
  look: ThemeLook | undefined,
  named: { key: string; name: string },
): WallPreset | undefined {
  if (!look) return undefined;
  const primary = shadesOf(look.primary);
  const accent = shadesOf(look.accent);
  const active = shadesOf(look.active);
  if (!primary || !accent || !active || !HEX.test(look.ground) || !decorations.has(look.decoration))
    return undefined;
  const preset: WallPreset = {
    ...named,
    ground: look.ground,
    primary,
    accent,
    active,
    decoration: look.decoration,
  };
  if (look.banner === undefined) return preset;
  const fill = shadesOf(look.banner.fill);
  return fill && typeof look.banner.greeting === 'string'
    ? { ...preset, banner: { fill, greeting: look.banner.greeting } }
    : undefined;
}

/**
What to draw a theme the server names with: the preset of its key, or, for a
custom theme, its own look. A look that is not whole is drawn as the preset it
was copied from, and failing that as Everyday, so the wall is never blank.
*/
export function presetOfTheme(theme: Theme | undefined, key: string): WallPreset {
  return theme?.isCustom === true
    ? (presetOfLook(theme.look, { key: theme.key, name: theme.name ?? theme.key }) ??
        presetOf(theme.copiedFrom))
    : presetOf(key);
}
