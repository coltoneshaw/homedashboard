import { createPolymorphicComponent, Paper } from '@mantine/core';
import type { PaperProps as MantinePaperProperties } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './Panel.module.css';

/**
What a panel is, inside a tile or a page.

- plain: a surface, nothing more.
- outlined: one thing in a list of things, on a page with no tiles (Admin).
- surface: raised from its tile; the thing that is on or playing.
- accent: the one that is on, in the family's colour.
- contrast: dark, for a picture or a camera.
- glass: dark and see-through, a card over a photo.
- fill: tinted, to hold a group together.
- lane: one column or row among several alike.
- dashed: a place where something could go.
- group: a quiet frame around related controls.
- urgent: it needs someone now; the attention colour, filled.
*/
type PanelKind =
  | 'plain'
  | 'outlined'
  | 'surface'
  | 'accent'
  | 'contrast'
  | 'night'
  | 'glass'
  | 'fill'
  | 'lane'
  | 'dashed'
  | 'group'
  | 'urgent';

interface PanelProperties extends Omit<
  MantinePaperProperties,
  'variant' | 'withBorder' | 'bg' | 'c' | 'bd'
> {
  kind?: PanelKind;
  /**
  A person's colour, for a `fill` that is theirs: their bar across a week.
  */
  personColor?: string;
}

const looks: Record<PanelKind, MantinePaperProperties> = {
  plain: {},
  outlined: { withBorder: true },
  surface: { variant: 'surface' },
  accent: { variant: 'accent' },
  contrast: { variant: 'contrast' },
  night: { variant: 'night' },
  glass: { variant: 'glass' },
  fill: { variant: 'fill' },
  lane: { variant: 'lane' },
  dashed: { variant: 'dashed' },
  group: { variant: 'group' },
  urgent: { variant: 'fill', bg: 'coral' },
};

function KindOfPanel({ kind = 'plain', personColor, className, ...rest }: PanelProperties) {
  const root = pick(classes, 'root');
  return (
    <Paper
      {...looks[kind]}
      {...(personColor ? { bg: personColor } : {})}
      className={className ? `${root} ${className}` : root}
      {...rest}
    />
  );
}

/**
A box that holds something inside a tile or a page. A screen says what the
box is with `kind` and how roomy with `p`; it never picks a border, a
background or a colour. The outer box of anything on a board is a `Tile`,
not this.
*/
export const Panel = createPolymorphicComponent<'div', PanelProperties>(KindOfPanel);
