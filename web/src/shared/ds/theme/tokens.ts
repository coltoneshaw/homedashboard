import type { MantineColorsTuple } from '@mantine/core';

/**
The raw values of the wall's design system. This file and the others in
shared/theme are the only place a colour, a size or a font is written down;
everything else reads them through the Mantine theme.

Sizes are written at the phone scale (1rem = 16px). The wall surface raises the
root font size with the viewport (see wallSurface.css), so on the 27-inch wall
every value here is drawn 1.5 times larger: body text 24px, blocks 30px apart.
*/

/**
The design colour of each tuple sits at this index, which is the shade Mantine fills with.
*/
export const FILL_SHADE = 5;

export const ink: MantineColorsTuple = [
  '#f2f0fa',
  '#d9d6e6',
  '#b4b1c4',
  '#8a8799',
  '#4a4a5a',
  '#1d1d27',
  '#17171f',
  '#121218',
  '#0b0b10',
  '#050508',
];

/**
The light counterpart of ink: what "primary" means in the dark scheme.
*/
export const chalk: MantineColorsTuple = [
  '#ffffff',
  '#ffffff',
  '#fbfaff',
  '#f7f6fd',
  '#f4f2fb',
  '#f2f0fa',
  '#e4e1f0',
  '#d9d6e6',
  '#c5c2d4',
  '#b4b1c4',
];

/**
Yellow: the whole family.
*/
export const sun: MantineColorsTuple = [
  '#fffbe6',
  '#fff6cc',
  '#fff0a8',
  '#ffea90',
  '#ffe682',
  '#ffe37a',
  '#f5d24a',
  '#e0bb2e',
  '#b89614',
  '#8a6f08',
];

/**
Coral: needs attention, and nothing else.
*/
export const coral: MantineColorsTuple = [
  '#fff0ec',
  '#ffddd4',
  '#ffc6b8',
  '#ffad9a',
  '#ff9a83',
  '#ff8a70',
  '#f06f52',
  '#d4573b',
  '#a8412a',
  '#7a2d1b',
];

/**
Christmas green, the dark surface of that preset.
*/
export const pine: MantineColorsTuple = [
  '#eef6ee',
  '#d5e8d8',
  '#a9cfb1',
  '#6fa67d',
  '#2f6b45',
  '#0f3d24',
  '#0c331e',
  '#092818',
  '#061d11',
  '#03120a',
];

/**
Christmas red, the banner of that preset.
*/
export const berry: MantineColorsTuple = [
  '#fff0f0',
  '#ffd9d9',
  '#f5b0b0',
  '#e98484',
  '#d94f4f',
  '#c92a2a',
  '#b02323',
  '#931c1c',
  '#741515',
  '#540e0e',
];

/**
Christmas spruce, what is on in that preset: the blue-green of a fir, well
away from the banner's red (which sits beside urgent and remove), from the
family's yellow and from coral. Deeper and less pale than Mint and Aqua, so
it is nobody's colour, and bluer than the green that says good.
*/
export const spruce: MantineColorsTuple = [
  '#e6f6f1',
  '#cdeae2',
  '#9fd6c8',
  '#6ec2ad',
  '#47b096',
  '#2fa487',
  '#229b7e',
  '#12866b',
  '#04765d',
  '#00664e',
];

/**
Valentine plum, the dark surface of that preset.
*/
export const plum: MantineColorsTuple = [
  '#f1ecef',
  '#dbcfd6',
  '#b79fad',
  '#927085',
  '#6e405c',
  '#4a1033',
  '#3d0d2a',
  '#2f0a21',
  '#220717',
  '#15040e',
];

/**
Valentine blush, the family colour of that preset.
*/
export const blush: MantineColorsTuple = [
  '#fff9fb',
  '#fff0f5',
  '#ffe1ec',
  '#ffd1e2',
  '#ffc2d9',
  '#ffb3cf',
  '#d193aa',
  '#a37384',
  '#75525f',
  '#47323a',
];

/**
Valentine rose, the banner of that preset.
*/
export const rose: MantineColorsTuple = [
  '#fceff3',
  '#f7d6e2',
  '#efadc4',
  '#e685a7',
  '#de5c89',
  '#d6336c',
  '#af2a59',
  '#892145',
  '#621732',
  '#3c0e1e',
];

/**
Easter moss, the dark surface of that preset.
*/
export const moss: MantineColorsTuple = [
  '#eff1ed',
  '#d8dbd2',
  '#b1b7a4',
  '#899277',
  '#626e49',
  '#3b4a1c',
  '#303d17',
  '#262f12',
  '#1b220d',
  '#111508',
];

/**
Easter grass, the family colour of that preset.
*/
export const grass: MantineColorsTuple = [
  '#fafdf5',
  '#f3fbe5',
  '#e8f7cb',
  '#dcf4b2',
  '#d1f098',
  '#c5ec7e',
  '#a2c267',
  '#7e9751',
  '#5b6d3a',
  '#374223',
];

/**
Easter violet, the banner of that preset.
*/
export const violet: MantineColorsTuple = [
  '#f3f0fc',
  '#e1d9f7',
  '#c2b3f0',
  '#a48de8',
  '#8567e1',
  '#6741d9',
  '#5435b2',
  '#422a8b',
  '#2f1e64',
  '#1d123d',
];

/**
Halloween tangerine, the family colour of that preset.
*/
export const tangerine: MantineColorsTuple = [
  '#fff8f1',
  '#ffeedb',
  '#ffddb8',
  '#ffcb94',
  '#ffba71',
  '#ffa94d',
  '#d18b3f',
  '#a36c31',
  '#754e23',
  '#472f16',
];

/**
Halloween cauldron, the dark surface of that preset.
*/
export const cauldron: MantineColorsTuple = [
  '#eeedf0',
  '#d5d1da',
  '#aaa3b5',
  '#807691',
  '#55486c',
  '#2b1a47',
  '#23153a',
  '#1c112d',
  '#140c21',
  '#0c0714',
];

/**
Halloween pumpkin, the banner of that preset.
*/
export const pumpkin: MantineColorsTuple = [
  '#fdf2ec',
  '#fadece',
  '#f6bd9e',
  '#f19b6d',
  '#ed7a3d',
  '#e8590c',
  '#be490a',
  '#943908',
  '#6b2906',
  '#411903',
];

/**
The colours a person can be. A person picks one of these and nothing else,
so no one is ever the colour of something the screen is saying: yellow is
the whole family, coral needs attention, and a theme's `active` is what is
on. They are all pale, and what the screen says with colour is strong.
*/
export const personColours = [
  { name: 'Sky', value: '#9ec9ff' },
  { name: 'Pink', value: '#ffb3d4' },
  { name: 'Mint', value: '#9be7b8' },
  { name: 'Lilac', value: '#cbb8ff' },
  { name: 'Aqua', value: '#9fe0e8' },
  { name: 'Lime', value: '#cfe89b' },
  { name: 'Sand', value: '#e3cfb4' },
  { name: 'Slate', value: '#b9c4d6' },
] as const;

/**
Which shade of a theme's `active` colour is drawn on a light page, and on a dark one.
*/
export const ACTIVE_SHADE = { light: 8, dark: 3 } as const;

export const surfaces = {
  light: {
    ground: '#f2f0fa',
    surface: '#ffffff',
    lane: '#f2f0fa',
    text: '#1d1d27',
    dimmed: '#4a4a5a',
    border: '#1d1d27',
  },
  dark: {
    ground: '#15141b',
    surface: '#23222c',
    lane: '#2c2b37',
    text: '#f2f0fa',
    dimmed: '#b4b1c4',
    border: '#0b0b10',
    contrast: '#0b0b10',
    shadow: '#0b0b10',
  },
  /**
  Text on a person colour, yellow or coral is ink in both schemes.
  */
  onFill: '#1d1d27',
  now: '#e03131',
} as const;

export const fonts = {
  text: "'Nunito Variable', Nunito, system-ui, sans-serif",
  display: "'Fredoka Variable', Fredoka, system-ui, sans-serif",
} as const;

/**
Text sizes in px at the phone scale. Five steps, no others.
*/
export const textPx = { xs: 12, sm: 14, md: 16, lg: 20, xl: 24 } as const;

/**
Heading sizes in px at the phone scale. h1 is the clock and the big numbers.
*/
export const headingPx = { h1: 56, h2: 36, h3: 26, h4: 20, h5: 16, h6: 14 } as const;

export const spacingPx = { xs: 4, sm: 8, md: 12, lg: 16, xl: 20 } as const;

export const radiusPx = { xs: 4, sm: 8, md: 10, lg: 20, xl: 32 } as const;

/**
One border width for every outlined thing, and one offset for the hard shadow in two depths.
*/
export const borderPx = 2;
export const shadowPx = { sm: 3, md: 6 } as const;

/**
Component sizes. Three per component: sm is dense (lists, phone), md is the
default, lg is the main touch target on the wall (84px there).
*/
export const controlPx = {
  button: {
    sm: { height: 36, paddingX: 14, text: 'sm' },
    md: { height: 44, paddingX: 20, text: 'md' },
    lg: { height: 56, paddingX: 28, text: 'lg' },
  },
  badge: {
    sm: { height: 22, paddingX: 8, text: 'xs' },
    md: { height: 28, paddingX: 12, text: 'sm' },
    lg: { height: 36, paddingX: 16, text: 'md' },
  },
  avatar: { sm: 28, md: 40, lg: 48, xl: 64 },
  tick: { sm: 20, md: 24, lg: 40 },
  progress: { sm: 8, md: 14, lg: 20 },
} as const;

/**
The five sizes an icon is drawn at, and the one weight of its line. Tabler
draws at 2 by default; 1.5 sits beside words without being heavier than them.
*/
export const iconPx = { xs: 14, sm: 16, md: 20, lg: 24, xl: 32 } as const;
export const ICON_STROKE = 1.5;

/**
The day schedule: how tall one hour is drawn.
Fourteen hours at this height fill the Today screen's schedule block on the wall.
*/
export const schedulePx = { hour: 44 } as const;

/**
The root font size on the wall surface: 16px on a phone, 23px at 2560 wide, capped for raw 4K.
*/
export const rootFontSize = 'clamp(16px, 0.9vw, 36px)';
