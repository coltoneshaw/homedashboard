import type { MantineColorsTuple } from '@mantine/core';

/**
A color a parent can pick for a theme: its name, and the color.
*/
export interface LookColor {
  name: string;
  value: string;
}

function channel(hex: string, at: number): number {
  return Number.parseInt(hex.slice(at, at + 2), 16);
}

/**
Ten shades of one picked color, palest first, with the pick at the fill
shade: lighter toward white above it, darker toward black below. The wall
draws a custom theme from these, so a parent picks one color and the rest
follows.
*/
export function shadesOf(pick: string): MantineColorsTuple {
  const toward = (target: number, strength: number) =>
    `#${[1, 3, 5]
      .map((at) =>
        Math.round(channel(pick, at) * (1 - strength) + target * strength)
          .toString(16)
          .padStart(2, '0'),
      )
      .join('')}`;
  const lighter = [0.92, 0.82, 0.65, 0.45, 0.2].map((strength) => toward(255, strength));
  const darker = [0.1, 0.25, 0.4, 0.55].map((strength) => toward(0, strength));
  return [...lighter, pick, ...darker] as unknown as MantineColorsTuple;
}

/**
The colors a theme's parts can be, as the picker offers them. A test holds
every one to the rules the server checks a custom theme against, so a parent
is never offered a color the server would refuse by itself.
*/
export const lookColors = {
  /**
  The page: light tints the words stay readable on.
  */
  ground: [
    { name: 'Cloud', value: '#f2f0fa' },
    { name: 'White', value: '#ffffff' },
    { name: 'Cream', value: '#fff9e8' },
    { name: 'Mist', value: '#eef5ff' },
    { name: 'Blush', value: '#fff0f4' },
    { name: 'Pistachio', value: '#f0f8e8' },
    { name: 'Lavender', value: '#f3eeff' },
    { name: 'Sand', value: '#f6f0e6' },
  ],
  /**
  Dark surfaces and filled buttons: white words sit on them.
  */
  primary: [
    { name: 'Ink', value: '#1d1d27' },
    { name: 'Navy', value: '#2b3a67' },
    { name: 'Plum', value: '#4a2c5a' },
    { name: 'Pine', value: '#1f4d3a' },
    { name: 'Wine', value: '#6b1f3a' },
    { name: 'Slate', value: '#3b4a5a' },
    { name: 'Teal', value: '#14585c' },
    { name: 'Brown', value: '#5a3a28' },
  ],
  /**
  The family color: dark words sit on it.
  */
  accent: [
    { name: 'Yellow', value: '#ffe37a' },
    { name: 'Peach', value: '#ffc6a0' },
    { name: 'Sky', value: '#9ec9ff' },
    { name: 'Mint', value: '#9be7b8' },
    { name: 'Lilac', value: '#cbb8ff' },
    { name: 'Pink', value: '#ffb3d4' },
    { name: 'Lime', value: '#cfe89b' },
    { name: 'Orange', value: '#ffb347' },
    { name: 'Aqua', value: '#9fe0e8' },
    { name: 'Sand', value: '#e3cfb4' },
  ],
  /**
  What is on or picked: read as words on the page, so mid to dark, and never red, coral or yellow.
  */
  active: [
    { name: 'Indigo', value: '#3f4aa8' },
    { name: 'Blue', value: '#3b5bdb' },
    { name: 'Cobalt', value: '#1c60b3' },
    { name: 'Violet', value: '#5b3fa6' },
    { name: 'Purple', value: '#7048e8' },
    { name: 'Teal', value: '#14585c' },
    { name: 'Cyan', value: '#0b7285' },
    { name: 'Green', value: '#2b8a3e' },
    { name: 'Forest', value: '#2e5d34' },
    { name: 'Navy', value: '#2b3a67' },
  ],
  /**
  The header banner: white or dark words sit on it.
  */
  banner: [
    { name: 'Red', value: '#c92a2a' },
    { name: 'Berry', value: '#a31d4a' },
    { name: 'Magenta', value: '#a61e73' },
    { name: 'Orange', value: '#c2570c' },
    { name: 'Gold', value: '#f5d24a' },
    { name: 'Forest', value: '#2e5d34' },
    { name: 'Emerald', value: '#0f7b5a' },
    { name: 'Teal', value: '#14585c' },
    { name: 'Blue', value: '#3b5bdb' },
    { name: 'Navy', value: '#2b3a67' },
    { name: 'Purple', value: '#7048e8' },
    { name: 'Plum', value: '#4a2c5a' },
    { name: 'Slate', value: '#3b4a5a' },
    { name: 'Ink', value: '#1d1d27' },
  ],
} as const satisfies Record<string, readonly LookColor[]>;
