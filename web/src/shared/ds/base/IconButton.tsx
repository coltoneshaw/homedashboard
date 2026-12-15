import { ActionIcon, createPolymorphicComponent } from '@mantine/core';
import type { ActionIconProps as ActionIconProperties } from '@mantine/core';

/**
What an icon button is for; the same words as `Button`, plus one.

- primary: the one that is on, or the main thing to do.
- quiet: a control among others: one more, one less, warmer, cooler.
- soft: a small action beside a row.
- soft-danger: it removes the row.
- ghost: a tool on a tile that should all but disappear until wanted.
*/
type IconButtonKind = 'primary' | 'quiet' | 'soft' | 'soft-danger' | 'ghost';

const looks: Record<IconButtonKind, Pick<ActionIconProperties, 'c' | 'color' | 'variant'>> = {
  primary: { variant: 'filled' },
  quiet: { variant: 'default' },
  soft: { variant: 'subtle' },
  'soft-danger': { variant: 'subtle', color: 'red' },
  ghost: { variant: 'subtle', color: 'gray', c: 'var(--mantine-color-text)' },
};

interface IconButtonProperties extends Omit<ActionIconProperties, 'c' | 'color' | 'variant'> {
  /**
  What pressing it does, for someone who cannot see the icon: "Edit Winnie".
  */
  label: string;
  kind?: IconButtonKind;
}

function KindOfIconButton({ kind = 'quiet', label, ...rest }: IconButtonProperties) {
  return <ActionIcon {...looks[kind]} aria-label={label} {...rest} />;
}

/**
A button that is only an icon. It always has a `label`, because the icon
alone says nothing to a screen reader; a screen says what it is for with
`kind` and never picks a colour or a variant.
*/
export const IconButton = createPolymorphicComponent<'button', IconButtonProperties>(
  KindOfIconButton,
);
