import { ActionIcon, createPolymorphicComponent } from '@mantine/core';
import type { ActionIconProps as ActionIconProperties } from '@mantine/core';
import type { Icon as Glyph } from '@tabler/icons-react';
import { pick } from '../internal/pick';
import { ICON_STROKE } from '../theme/tokens';
import classes from './IconButton.module.css';

/**
What an icon button is for; the same words as `Button`, plus one.

- primary: the one that is on, or the main thing to do.
- quiet: a control among others: one more, one less, warmer, cooler.
- soft: a small action beside a row. Gray at rest so a list of them does
  not shout, the accent under the pointer or when it is on (`isActive`),
  fainter when it cannot be used.
- soft-danger: it removes the row.
- ghost: a tool on a tile that should all but disappear until wanted.
- float: a small tool that floats over what it works on (the picked tile
  while arranging): drawn small and translucent, it takes a press across a
  much larger invisible area that grows with the screen, at least 44
  pixels and 64 on the wall. Its `size` is its own.
- float-danger: a float that removes what it sits on.
*/
type IconButtonKind =
  | 'primary'
  | 'quiet'
  | 'soft'
  | 'soft-danger'
  | 'ghost'
  | 'float'
  | 'float-danger';

const looks: Record<IconButtonKind, Pick<ActionIconProperties, 'c' | 'color' | 'variant'>> = {
  primary: { variant: 'filled' },
  quiet: { variant: 'default' },
  soft: { variant: 'subtle' },
  'soft-danger': { variant: 'subtle', color: 'red' },
  ghost: { variant: 'subtle', color: 'gray', c: 'var(--mantine-color-text)' },
  float: { variant: 'subtle', color: 'gray' },
  'float-danger': { variant: 'subtle', color: 'red' },
};

// The kinds with a class of their own, for the states and shapes Mantine does not draw.
const kindClass: Partial<Record<IconButtonKind, string>> = {
  soft: 'soft',
  float: 'float',
  'float-danger': 'float',
};

interface IconButtonProperties extends Omit<ActionIconProperties, 'c' | 'color' | 'variant'> {
  /**
  What pressing it does, for someone who cannot see the icon: "Edit Winnie".
  */
  label: string;
  kind?: IconButtonKind;
  /**
  Which picture: a Tabler icon, passed as it is imported. The button draws
  it at the size and weight that go with its own size.
  */
  icon?: Glyph;
  /**
  It is on: the filter it stands for is applied, the panel it opens is open.
  */
  isActive?: boolean;
  /**
  The hit area is the wall's touch size, and the picture stays small inside it.
  */
  isTouchSized?: boolean;
}

// How much of the button its icon fills, so there is always room around it.
const ICON_FILLS = '60%';

// In a touch-sized button the picture is small: the room around it is the hit area.
const ICON_FILLS_TOUCH = '45%';

// A soft button's color at rest. Mantine gives a button its colors as variables
// on the element itself, so that is where this goes; its other states are in the CSS.
// These replace Mantine's own variables, so a touch-sized one carries its size here too.
const softColors = () => ({ root: { '--ai-color': 'var(--mantine-color-dimmed)' } });
const softTouchColors = () => ({
  root: { '--ai-color': 'var(--mantine-color-dimmed)', '--ai-size': 'var(--wall-touch)' },
});

function KindOfIconButton({
  kind = 'quiet',
  label,
  icon: Picture,
  isActive = false,
  isTouchSized = false,
  className,
  children,
  ...rest
}: IconButtonProperties) {
  const own = kindClass[kind];
  return (
    <ActionIcon
      {...looks[kind]}
      aria-label={label}
      {...(own === 'float' && { title: label })}
      {...(kind === 'float' && { 'data-plain': true })}
      {...(isTouchSized && { size: 'var(--wall-touch)' })}
      {...(kind === 'soft' && { vars: isTouchSized ? softTouchColors : softColors })}
      {...(isActive && { 'data-active': true, 'aria-pressed': true })}
      className={[own ? pick(classes, own) : undefined, className].filter(Boolean).join(' ')}
      {...rest}
    >
      {Picture ? (
        <Picture
          size={isTouchSized ? ICON_FILLS_TOUCH : ICON_FILLS}
          stroke={ICON_STROKE}
          aria-hidden
        />
      ) : (
        children
      )}
    </ActionIcon>
  );
}

/**
A button that is only an icon. It always has a `label`, because the icon
alone says nothing to a screen reader; a screen says what it is for with
`kind`, which picture with `icon`, and never picks a color, a variant or
a size for the picture.
*/
export const IconButton = createPolymorphicComponent<'button', IconButtonProperties>(
  KindOfIconButton,
);
