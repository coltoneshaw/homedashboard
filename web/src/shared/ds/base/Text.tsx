import { createPolymorphicComponent, Text as MantineText } from '@mantine/core';
import type { TextProps as MantineTextProperties } from '@mantine/core';

/**
How heavy the words are.

- body: a sentence.
- strong: the name of the thing, or the number that matters.
- label: a small heading over a group of things.
- code: something a machine wrote, read letter by letter: an id, an address.
*/
type TextKind = 'body' | 'strong' | 'label' | 'code';

/**
How loud the words are.

- plain: read this.
- quiet: here if you want it; a detail under something stronger.
- attention: someone should look at this.
- urgent: this failed.
*/
type TextTone = 'plain' | 'quiet' | 'attention' | 'urgent';

const kinds: Record<TextKind, Pick<MantineTextProperties, 'fw' | 'ff' | 'variant'>> = {
  body: {},
  strong: { fw: 700 },
  label: { variant: 'label' },
  code: { ff: 'monospace' },
};

const tones: Record<TextTone, Pick<MantineTextProperties, 'c'>> = {
  plain: {},
  quiet: { c: 'dimmed' },
  attention: { c: 'coral' },
  urgent: { c: 'red' },
};

interface TextProperties extends Omit<
  MantineTextProperties,
  'c' | 'color' | 'fw' | 'ff' | 'fz' | 'variant' | 'gradient'
> {
  kind?: TextKind;
  tone?: TextTone;
}

function KindOfText({ kind = 'body', tone = 'plain', ...rest }: TextProperties) {
  return <MantineText {...kinds[kind]} {...tones[tone]} {...rest} />;
}

/**
Words on a screen. A screen says how heavy with `kind`, how loud with `tone`
and how big with `size`; it never picks a colour or a weight. A note under
something is `size="sm" tone="quiet"`.
*/
export const Text = createPolymorphicComponent<'p', TextProperties>(KindOfText);
