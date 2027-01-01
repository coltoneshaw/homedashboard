import type { MantineColorsTuple } from '@mantine/core';

/**
The raw values of the wall's design system. This file and the others in
shared/theme are the only place a color, a size or a font is written down;
everything else reads them through the Mantine theme.

Sizes are written at the phone scale (1rem = 16px). The wall surface raises the
root font size with the viewport (see wallSurface.css), so on the 27-inch wall
every value here is drawn 1.5 times larger: body text 24px, blocks 30px apart.
*/

/**
The design color of each tuple sits at this index, which is the shade Mantine fills with.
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
it is nobody's color, and bluer than the green that says good.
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
Valentine's plum, the dark surface of that preset.
*/
export const plum: MantineColorsTuple = [
  '#fbeff6',
  '#e6d5df',
  '#c6aebc',
  '#9a778c',
  '#6d415c',
  '#4a1535',
  '#3f122d',
  '#320e24',
  '#250a1a',
  '#190712',
];

/**
Spring moss, the dark surface of Easter.
*/
export const moss: MantineColorsTuple = [
  '#f2f7ea',
  '#dae2d1',
  '#b7c3ac',
  '#869879',
  '#556d45',
  '#2e4a1c',
  '#273f18',
  '#1f3213',
  '#17250e',
  '#10190a',
];

/**
Lilac, the banner of Easter and of the New Year.
*/
export const lilac: MantineColorsTuple = [
  '#f5f0fb',
  '#e5dcf1',
  '#cdbde2',
  '#ab92cc',
  '#8a68b7',
  '#6f46a6',
  '#5e3c8d',
  '#4b3071',
  '#382353',
  '#261838',
];

/**
Night aubergine, the dark surface of Halloween.
*/
export const aubergine: MantineColorsTuple = [
  '#f5f0f9',
  '#ddd5e3',
  '#b8adc1',
  '#867593',
  '#533e65',
  '#2b1140',
  '#250e36',
  '#1d0c2c',
  '#160820',
  '#0f0616',
];

/**
Pumpkin, the banner of Halloween.
*/
export const pumpkin: MantineColorsTuple = [
  '#fff4e6',
  '#ffe8d0',
  '#ffd7ae',
  '#ffbe7f',
  '#ffa650',
  '#ff922b',
  '#d97c25',
  '#ad631d',
  '#804916',
  '#57320f',
];

/**
Cocoa brown, the dark surface of Thanksgiving.
*/
export const cocoa: MantineColorsTuple = [
  '#f9f2ea',
  '#e3d9d0',
  '#c2b4a8',
  '#948172',
  '#674d3b',
  '#42240f',
  '#381f0d',
  '#2d180a',
  '#211208',
  '#160c05',
];

/**
Leaf-fall rust, the banner of Thanksgiving.
*/
export const rust: MantineColorsTuple = [
  '#fbefe7',
  '#f0dbce',
  '#e0bcaa',
  '#ca9276',
  '#b36843',
  '#a1461a',
  '#893c16',
  '#6d3012',
  '#50230d',
  '#371809',
];

/**
Midnight blue, the dark surface of the New Year.
*/
export const midnight: MantineColorsTuple = [
  '#eef1fb',
  '#d3d7e5',
  '#abb0c4',
  '#737b97',
  '#3b4569',
  '#0e1a45',
  '#0c163b',
  '#0a122f',
  '#070d22',
  '#050917',
];

/**
The colors a person can be. A person picks one of these and nothing else,
so no one is ever the color of something the screen is saying: yellow is
the whole family, coral needs attention, and a theme's `active` is what is
on. They are all pale, and what the screen says with color is strong.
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
Which shade of a theme's `active` color is drawn on a light page, and on a dark one.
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
    /**
    A finished thing: a gray surface and its text, lighter than an open one and still readable.
    */
    done: { surface: '#e6e5ee', text: '#55556a' },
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
    done: { surface: '#3b3a48', text: '#c8c5d8' },
  },
  /**
  Words in the attention tone. The coral used for dots and badges is too pale
  to read as text, so words use a deeper one: `light` on the page and a card,
  `onFill` on yellow and a person's color, `onNight` on a dark surface (and
  `dark` is the dark scheme's page and card). Each clears 4.5 to 1 on what it sits on.
  */
  attention: { light: coral[8], dark: coral[3], onFill: coral[9], onNight: coral[3] },
  /**
  Text on a person color, yellow or coral is ink in both schemes.
  */
  onFill: '#1d1d27',
  /**
  Near-black that stays near-black in both schemes: the timer tile while it rings.
  */
  night: '#0b0b10',
  now: '#e03131',
} as const;

/**
The night track of the clock tile's daylight bar, in each scheme. The day fill
is the preset's own primary (see wallVariables.ts).
*/
export const daylightNight = { light: '#d6d3e6', dark: ink[4] } as const;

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

/**
Type sizes in px for a phone 390 wide, by role (itemName: a widget's title or a list row's name). Below the phone breakpoint the shared
text parts draw these instead of the sizes above. Moving a role is one edit, here.
The owner, December 22: phone text was too big.
*/
export const phoneTypePx = {
  pageTitle: 24,
  itemName: 16,
  bigNumber: 22,
  body: 14,
  label: 11,
} as const;

export const spacingPx = { xs: 4, sm: 8, md: 12, lg: 16, xl: 20 } as const;

export const radiusPx = { xs: 4, sm: 8, md: 10, lg: 20, xl: 32 } as const;

/**
One border width for every outlined thing (1 px, the owner's pick, q652), and one offset for the hard shadow in two depths.
*/
export const borderPx = 1;

/**
The stroke of a mark that carries meaning, not an outline: the pace marker, the zero
line, the who-is-here ring and the mark rings. In rem, so it keeps its weight as the
wall grows; outlines thinned in q652 and marks did not.
*/
export const markStrokePx = 2;
/*
The smallest a thing a thumb must hit may be, on any screen, and the
thickness of the ring that shows where the keyboard is.
*/
export const touchPx = 44;
/**
The least a thumb's target is on a touch screen (q256: about 48 on the wall and the phone).
`touchPx` grows with the wall's root size, so a wall is past this already; a phone keeps a
16 px root and would get the bare 44. In CSS (wallSurface.css), under a coarse pointer.
*/
export const touchCoarsePx = 48;
/**
What a thing a mouse presses may be at the least, on a screen that is not a touch screen.
*/
export const pressPx = 32;
/**
The shortest a board's row may be on a window it fits into (12.5rem at the phone
scale): every tile's smallest size draws whole at this height, and a tile
three rows tall still fits whole on a 1280x800 laptop. A board whose rows
would be shorter scrolls a whole row at a time instead.
*/
export const boardRowLeastPx = 200;
/**
How wide a form's repeated row is before its fields go two across and then all across, measured
on the row itself (a container), not the screen: a row in a narrow column stays one field wide.
*/
export const formRowWide = { two: '24rem', all: '40rem' } as const;
/**
How wide a row of big counts (a year's goals by how they stand) is before its four counts go one
row across instead of two rows of two, measured on the row itself (a container).
*/
export const countsRowWide = '560px';
/**
The most a note under a reading word may be wide (the server's sentence when a tap fails), so it
wraps in a narrow tile and a phone instead of running off the screen.
*/
export const readingNoteWide = '16rem';
/**
The narrow column of an Admin section, where settings and small forms sit beside the lists
(420 px at the phone scale, the owner's pick, q1069).
*/
export const adminAsideWide = '26.25rem';
/**
The most a list under a search field may be tall, so it stays above the keyboard on a phone and
scrolls inside itself.
*/
export const searchListTall = 'min(22rem, 40dvh)';
/**
How wide a pop-out is on a wall or a laptop: a third of the screen, never narrow.
*/
export const popOutWide = 'max(30rem, 34vw)';
export const focusRingPx = 3;
export const shadowPx = { sm: 3, md: 6 } as const;

/**
Arranging's quiet look. A float icon button (and every control on a picked
tile or in the arrange pill) is drawn at `drawn` and pressed across `hit`,
both in rem so they grow with the wall's root size: 30 and 45 up to a laptop,
43 and 64 on a 2560 wall. The picked tile wears a `ring` that wide, `ringGap`
off its edge, and lifts by `lift`. A soft surface's edge is a `hairline`.
*/
export const arrangePx = { drawn: 30, hit: 45, ring: 2, ringGap: 3, lift: 2, hairline: 1 } as const;

/**
The soft shadows of arranging, in place of the hard one: `float` under a
small control, `lift` under the picked tile and the pill, `high` under a tile
being carried.
*/
export const softShadows = {
  float: '0 0.0625rem 0.1875rem color-mix(in srgb, var(--mantine-color-black) 10%, transparent)',
  lift: '0 0.125rem 0.375rem color-mix(in srgb, var(--mantine-color-black) 8%, transparent), 0 0.875rem 2.125rem -0.625rem color-mix(in srgb, var(--mantine-color-black) 28%, transparent)',
  high: '0 0.375rem 0.875rem color-mix(in srgb, var(--mantine-color-black) 12%, transparent), 0 1.75rem 3.75rem -1rem color-mix(in srgb, var(--mantine-color-black) 38%, transparent)',
} as const;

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
  progress: { sm: 4, md: 6, lg: 6 },
} as const;

/**
The six sizes an icon is drawn at, and the one weight of its line. Tabler
draws at 2 by default; 1.5 sits beside words without being heavier than them.
`hero` is the weather tile's picture.
*/
export const iconPx = { xs: 14, sm: 16, md: 20, lg: 24, xl: 32, hero: 150 } as const;
export const ICON_STROKE = 1.5;

/**
The day schedule: how tall one hour is drawn.
Fourteen hours at this height fill the Today screen's schedule block on the wall.
The now bubble sits `bubbleInset` in from the lane's left edge, as Mantine's day view puts it.
*/
export const schedulePx = { hour: 44, bubbleInset: 30 } as const;

/**
The root font size on the wall surface: 16px on a phone, 23px at 2560 wide, capped for raw 4K.
*/
/**
The thickest a progress bar, its track or a segment is drawn, and the tallest a
"today" mark is. Real px, not rem: the wall raises the root font size, so a rem cap
would grow there. Alex, December 22: the bars were far too heavy.
*/
export const barMaxPx = 6;
export const todayMarkMaxPx = 12;
/**
The outline of a bar or segment: thin, so the fill still shows inside 6px.
*/
export const barLinePx = 1;

/**
How much a dark glass card blurs the photo behind it.
*/
export const glassBlurPx = 14;
/**
The heavy weight of a progress bar, for a screen where the bar is the picture, like
a kid's spending pace (the owner, December 22). A part asks for it with `weight="thick"`;
the 6px cap stays the default.
*/
export const barThickPx = 14;
export const todayMarkThickPx = 24;

export const rootFontSize = 'clamp(16px, 0.9vw, 36px)';

/**
A size that is full on the wall (2560 wide) and shrinks with the screen, to
`floor` of itself on a phone. For the few things that must stay big on the
wall and still fit a phone: a countdown, a headline on a card.
*/
export const fitToScreen = (size: number, floor = 0.35) =>
  `clamp(${Math.round(size * floor)}px, ${(size / 25.6).toFixed(2)}vw, ${size}px)`;

/**
The sound cards and timers, sized for the wall.
*/
export const soundSize = { ring: 200, time: 72, headline: 88, notice: 72, preset: 120 } as const;

/**
The loud borders: a callout's edge, and the thin frame an alarm pulses in.
*/
export const soundBorder = { callout: '6px', banner: '4px', frame: 'min(8px, 1vw)' } as const;

/**
How wide a card's text and buttons want to be before they wrap under the ring.
*/
export const soundBasis = { text: '1 1 200px', action: '1 1 160px' } as const;

/**
A barbell plate's paint, the same on every theme because the plates in a gym
are: the face, the number on it and, for a pale plate, an edge in the theme's
border color so it reads on a light theme. Keyed by
unit, then by the plate's weight in hundredths. `height` is its share of the
tallest plate of that unit, gentle steps so a small plate still reads.
*/
export interface PlatePaint {
  face: string;
  number: string;
  isPale?: true;
  height: number;
}

const plateInk = '#1d1d27';
const plateWhite = '#ffffff';

export const platePaint: Record<'lb' | 'kg', Readonly<Record<number, PlatePaint>>> = {
  lb: {
    4500: { face: '#2f6fde', number: plateWhite, height: 1 },
    3500: { face: '#f2c230', number: plateInk, height: 0.88 },
    2500: { face: '#2f9e5a', number: plateWhite, height: 0.77 },
    1000: { face: '#f7f7fa', number: plateInk, isPale: true, height: 0.66 },
    500: { face: '#e0443a', number: plateWhite, height: 0.55 },
    250: { face: '#5c5a6b', number: plateWhite, height: 0.5 },
  },
  kg: {
    2500: { face: '#e0443a', number: plateWhite, height: 1 },
    2000: { face: '#2f6fde', number: plateWhite, height: 0.94 },
    1500: { face: '#f2c230', number: plateInk, height: 0.86 },
    1000: { face: '#2f9e5a', number: plateWhite, height: 0.77 },
    500: { face: '#f7f7fa', number: plateInk, isPale: true, height: 0.66 },
    250: { face: '#5c5a6b', number: plateWhite, height: 0.55 },
    125: { face: '#c9c7d4', number: plateInk, isPale: true, height: 0.5 },
  },
};

/**
The bar's own paint: the shaft, the stop the plates rest against and the sleeve end.
*/
export const barPaint = {
  shaft: '#9a98a8',
  stop: '#6e6c7c',
  sleeve: '#c9c7d4',
  ink: plateInk,
} as const;

/**
A plate the tables do not know: drawn in the stop's gray with a white number.
*/
export const unknownPlatePaint: PlatePaint = {
  face: barPaint.stop,
  number: plateWhite,
  height: 0.5,
};
