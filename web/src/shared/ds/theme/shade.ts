import { contrast, READABLE } from './legible';
import { surfaces } from './tokens';

/**
The shade under words laid over a picture, solid so nothing of the picture
shows behind them: the theme's dark surface when every color of words clears
4.5 to 1 on it, and night when it does not.
*/
export function shadeColor(surface: string, words: readonly string[]): string {
  return isLegibleOn(surface, words) ? surface : surfaces.night;
}

/**
Whether every color of words clears 4.5 to 1 on a color.
*/
export function isLegibleOn(color: string, words: readonly string[]): boolean {
  return words.every((word) => contrast(word, color) >= READABLE);
}
