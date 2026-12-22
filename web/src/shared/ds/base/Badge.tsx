import { Badge as MantineBadge, createPolymorphicComponent } from '@mantine/core';
import type { BadgeProps as MantineBadgeProperties } from '@mantine/core';

/**
What a badge says. The look follows from it, in every theme.

- strong: the one that matters most here ("Now", "2 left").
- plain: a fact, with no judgement ("On track", "Not connected").
- family: about the whole family, or a reward.
- good: it is done, on, or working.
- attention: someone should look at this.
- urgent: someone should look at this now.
*/
export type BadgeTone = 'strong' | 'plain' | 'family' | 'good' | 'attention' | 'urgent';

const looks: Record<BadgeTone, Pick<MantineBadgeProperties, 'color' | 'variant'>> = {
  strong: {},
  plain: { variant: 'default' },
  family: { color: 'sun' },
  good: { color: 'green' },
  attention: { color: 'coral' },
  urgent: { color: 'red' },
};

interface BadgeProperties extends Omit<MantineBadgeProperties, 'color' | 'variant'> {
  tone?: BadgeTone;
  /**
  A person's colour, for a badge that is about that person. It wins over
  the tone: a person's colour always means that person.
  */
  personColor?: string;
}

function ToneOfBadge({ tone = 'strong', personColor, ...rest }: BadgeProperties) {
  const look = personColor === undefined ? looks[tone] : { color: personColor };
  return <MantineBadge {...look} {...rest} />;
}

/**
The one badge: a status or a count, never a button. A screen says what the
badge means with `tone` and how big with `size`; it never picks a colour or
a variant.
*/
export const Badge = createPolymorphicComponent<'div', BadgeProperties>(ToneOfBadge);
