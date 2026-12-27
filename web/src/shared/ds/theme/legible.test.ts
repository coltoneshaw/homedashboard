import { DEFAULT_THEME } from '@mantine/core';
import { describe, expect, it } from 'vitest';
import type { ThemeLook } from '@/lib/wire';
import { themeBanner, themeLook } from '@/test/wireFixtures';
import { illegible } from './legible';
import { berry, ink, pine, spruce, sun } from './tokens';

/**
The server's own cases (internal/themes/legible_test.go): the warning and the
refusal say the same thing about the same look.
*/
const indigo = [...DEFAULT_THEME.colors.indigo];
const base = (): ThemeLook =>
  themeLook({
    ground: ink[0],
    primary: [...ink],
    accent: [...sun],
    active: [...indigo],
    decoration: 'none',
  });
const christmas = (): ThemeLook =>
  themeLook({
    ground: pine[0],
    primary: [...pine],
    accent: [...sun],
    active: [...spruce],
    banner: themeBanner({ fill: [...berry], greeting: 'Merry Christmas' }),
    decoration: 'lights',
  });
const edit = (look: ThemeLook, change: Partial<ThemeLook>): ThemeLook => ({ ...look, ...change });
const at = (shades: readonly string[], index: number, value: string) =>
  shades.map((shade, place) => (place === index ? value : shade));

const nineShades = themeBanner({ fill: berry.slice(0, 9), greeting: 'Hello' });
const grayBanner = themeBanner({ fill: at(berry, 5, '#777777'), greeting: 'Hello' });

describe('illegible', () => {
  it.each<[string, ThemeLook, string]>([
    ['everyday', base(), ''],
    ['christmas', christmas(), ''],
    [
      'christmas without a banner',
      (() => {
        const { banner: _banner, ...rest } = christmas();
        return rest;
      })(),
      '',
    ],
    [
      'page color in capitals',
      edit(base(), { ground: '#F2F0FA' }),
      'The page color must be written #rrggbb.',
    ],
    [
      'page color short',
      edit(base(), { ground: '#fff' }),
      'The page color must be written #rrggbb.',
    ],
    [
      'accent of nine',
      edit(base(), { accent: sun.slice(0, 9) }),
      'The accent color needs ten shades.',
    ],
    [
      'a shade not a color',
      edit(base(), { active: at(indigo, 2, 'blue') }),
      'Every shade of the active color must be written #rrggbb.',
    ],
    [
      'banner of nine',
      edit(christmas(), { banner: nineShades }),
      'The banner color needs ten shades.',
    ],
    [
      'dark page',
      edit(base(), { ground: '#333333' }),
      'The active color is too faint on the page.',
    ],
    [
      'pale active',
      edit(base(), { active: at(indigo, 8, '#bac8ff') }),
      'The active color is too faint on the page.',
    ],
    [
      'dark active',
      edit(base(), { active: at(indigo, 3, '#364fc7') }),
      'The active color is too faint on a dark card.',
    ],
    [
      'gray page',
      edit(base(), { ground: '#a0a0a0' }),
      'The active color is too faint on the page.',
    ],
    [
      'pale primary',
      edit(base(), { primary: at(ink, 5, '#b4b1c4') }),
      'White words are too faint on the primary color.',
    ],
    [
      'dark accent',
      edit(base(), { accent: at(sun, 5, '#4a4a5a') }),
      'Dark words are too faint on the accent color.',
    ],
    [
      'dark pale accent',
      edit(base(), { accent: at(sun, 0, '#4a4a5a') }),
      'Words are too faint on the palest accent shade, where a date that matters sits.',
    ],
    [
      'gray banner',
      edit(christmas(), { banner: grayBanner }),
      'The greeting cannot be read on the banner color.',
    ],
    [
      'white page with pale active',
      edit(base(), { ground: '#ffffff', active: at(indigo, 8, '#9ec9ff') }),
      'The active color is too faint on the page.',
    ],
    [
      'red active',
      edit(base(), { active: at(indigo, 8, '#b02323') }),
      'The active color is too close to red.',
    ],
    [
      'active as the accent',
      edit(christmas(), { accent: [...spruce], active: at(spruce, 3, '#6ec2ad') }),
      'The active color is too close to the accent color.',
    ],
    [
      'red primary',
      edit(base(), { primary: at(ink, 5, '#c0392b') }),
      'Attention words are too faint on the primary color.',
    ],
  ])('%s', (_name, look, say) => {
    expect(illegible(look)).toBe(say);
  });
});
