import { Button as MantineButton, createPolymorphicComponent } from '@mantine/core';
import type { ButtonProps as MantineButtonProperties } from '@mantine/core';

/**
What a button is for. The look follows from it, in every theme.

- primary: the main thing to do here. One per group.
- family: something the whole family does together ("Add a goal").
- quiet: everything else.
- soft: a small action beside a row that should not shout.
- danger: it removes or revokes something; the confirming button.
- soft-danger: the same, beside a row, before it is confirmed.
- bare: only its words or its icon until it is pressed: a key on a pad.
*/
type ButtonKind = 'primary' | 'family' | 'quiet' | 'soft' | 'danger' | 'soft-danger' | 'bare';

const looks: Record<ButtonKind, Pick<MantineButtonProperties, 'color' | 'variant'>> = {
  primary: {},
  family: { color: 'sun' },
  quiet: { variant: 'default' },
  soft: { variant: 'light' },
  danger: { color: 'red' },
  'soft-danger': { color: 'red', variant: 'light' },
  bare: { variant: 'subtle' },
};

interface ButtonProperties extends Omit<MantineButtonProperties, 'color' | 'variant'> {
  kind?: ButtonKind;
}

function KindOfButton({ kind = 'primary', ...rest }: ButtonProperties) {
  return <MantineButton {...looks[kind]} {...rest} />;
}

/**
The one button. A screen says what the button is for with `kind` and how big
with `size`; it never picks a colour or a variant. It is Mantine's button
underneath, so `leftSection`, `loading`, `component={Link}` and the rest
work as they do there.
*/
export const Button = createPolymorphicComponent<'button', ButtonProperties>(KindOfButton);
