import { createPolymorphicComponent, Text as MantineText } from '@mantine/core';
import type { TextProps as MantineTextProperties } from '@mantine/core';
import { phoneRoleClass } from '../theme/phoneRole';
import type { PhoneRole } from '../theme/phoneRole';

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
  attention: { c: 'var(--mantine-color-attention)' },
  urgent: { c: 'red' },
};

interface TextProperties extends Omit<
  MantineTextProperties,
  'c' | 'color' | 'fw' | 'ff' | 'fz' | 'variant' | 'gradient'
> {
  kind?: TextKind;
  tone?: TextTone;
  /**
  What the words are on a phone. Left out, body text takes the body role; a label
  always takes the label role.
  */
  phone?: Extract<PhoneRole, 'itemName'>;
  /**
  The words are clamped (`lineClamp`) and the whole of them is one press away:
  the button or link around them opens the thing, where they are whole. Marked
  `data-whole-on-tap`, so the layout report does not count the clamp as cut.
  Without `lineClamp` it does nothing. Only inside something pressable; the
  layout report counts it as cut anywhere else.
  */
  isWholeOnTap?: boolean;
}

function KindOfText({
  kind = 'body',
  tone = 'plain',
  phone,
  className,
  isWholeOnTap = false,
  ...rest
}: TextProperties) {
  // A part that sets its own size (`size`) keeps it; one without takes its role.
  const role = phone ?? (kind === 'label' || rest.size !== undefined ? undefined : 'body');
  const own = role ? phoneRoleClass(role) : undefined;
  return (
    <MantineText
      {...kinds[kind]}
      {...tones[tone]}
      {...rest}
      {...(isWholeOnTap && rest.lineClamp !== undefined ? { 'data-whole-on-tap': true } : {})}
      className={[own, className].filter(Boolean).join(' ') || undefined}
    />
  );
}

/**
Words on a screen. A screen says how heavy with `kind`, how loud with `tone`
and how big with `size`; it never picks a color or a weight. A note under
something is `size="sm" tone="quiet"`.
*/
export const Text = createPolymorphicComponent<'p', TextProperties>(KindOfText);
