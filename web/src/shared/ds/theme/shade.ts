import { contrast, over, READABLE } from './legible';
import { surfaces } from './tokens';

/**
The least a shade covers a picture, from 0 to 100: below this the picture
fights the words even where the numbers would allow it.
*/
export const SHADE_LEAST = 70;

/**
The shade under words laid over a picture: the theme's dark surface, strong
enough that every color of words on it clears 4.5 to 1 whatever the picture
is under it, from white to black. A theme whose dark surface cannot do it even
when solid falls back to night. `strength` is a percent.
*/
export function shadeOver(
  surface: string,
  words: readonly string[],
): { color: string; strength: number } {
  for (const color of [surface, surfaces.night]) {
    for (let strength = SHADE_LEAST; strength <= 100; strength += 2) {
      if (isLegibleAt(color, strength, words)) return { color, strength };
    }
  }
  return { color: surfaces.night, strength: 100 };
}

/**
Whether every color of words clears 4.5 to 1 on a color laid at a strength
over a white and over a black picture: the two worst pictures there are.
*/
export function isLegibleAt(color: string, strength: number, words: readonly string[]): boolean {
  return ['#ffffff', '#000000'].every((picture) => {
    const under = over(color, picture, strength / 100);
    return words.every((word) => contrast(word, under) >= READABLE);
  });
}

/**
The shade as a CSS color: the surface at its strength over what is behind it.
*/
export function shadeColor(surface: string, words: readonly string[]): string {
  const { color, strength } = shadeOver(surface, words);
  return `color-mix(in srgb, ${color} ${String(strength)}%, transparent)`;
}
