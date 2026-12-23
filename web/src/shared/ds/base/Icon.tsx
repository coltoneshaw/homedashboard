import { rem } from '@mantine/core';
import type { CSSProperties } from 'react';
import type { Icon as Glyph } from '@tabler/icons-react';
import { pick } from '../internal/pick';
import { ICON_STROKE, iconPx } from '../theme/tokens';
import classes from './Icon.module.css';

/**
How big an icon is drawn. There are six sizes and no others.

- xs: inside a small mark, such as a face-sized dot.
- sm: beside a line of small words, and in a row of a list.
- md: beside a line of words, and in a button.
- lg: a heading's icon, or the one thing on a small tile.
- xl: the picture on a tile.
- hero: the one big picture a tile is about, such as the weather tile's icon.
*/
type IconSize = keyof typeof iconPx;

/**
What state the thing the icon stands for is in.

- inherit: the colour of what it sits in: a button, a sentence.
- quiet: there, and not in use: inactive.
- active: on, picked, or the one being used; the theme's `active` colour.
- disabled: cannot be used now.
- attention: someone should look at this.
*/
type IconTone = 'inherit' | 'quiet' | 'active' | 'disabled' | 'attention';

/**
Which picture an icon is: a Tabler icon, as it is imported. What a manifest
or a list of actions holds when it names an icon for someone else to draw.
*/
export type IconPicture = Glyph;

interface IconProperties {
  /**
  Which picture: a Tabler icon, passed as it is imported.
  */
  of: Glyph;
  size?: IconSize;
  tone?: IconTone;
  /**
  What it says, when the icon stands alone with no words beside it. Left
  out, the icon is decoration and a screen reader passes over it.
  */
  label?: string;
  /**
  Where it sits, for a part of the design system that places it: never a size or a colour.
  */
  className?: string;
}

/**
One icon, drawn the one way icons are drawn here: one of six sizes, one
weight of line, and a colour that says what state it is in. A screen never
gives an icon a number for its size or a colour of its own.
*/
export function Icon({
  of: Picture,
  size = 'md',
  tone = 'inherit',
  label,
  className,
}: IconProperties) {
  const sized: CSSProperties & Record<'--icon-size', string> = { '--icon-size': rem(iconPx[size]) };
  return (
    // The size is a CSS variable, not the SVG's width and height attributes,
    // which take no calc(). A part that sizes its icons in its own CSS still wins.
    <Picture
      style={sized}
      stroke={ICON_STROKE}
      className={[pick(classes, 'icon'), className].filter(Boolean).join(' ')}
      data-tone={tone}
      {...(label === undefined ? { 'aria-hidden': true } : { role: 'img', 'aria-label': label })}
    />
  );
}
