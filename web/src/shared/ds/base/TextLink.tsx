import { Anchor, createPolymorphicComponent } from '@mantine/core';
import type { AnchorProps as AnchorProperties } from '@mantine/core';
import type { ReactNode } from 'react';

interface TextLinkProperties extends Pick<AnchorProperties, 'size'> {
  children: ReactNode;
  /**
  link: looks like a link. plain: looks like the words around it (a title
  that is also the way home).
  */
  kind?: 'link' | 'plain';
  /**
  Keeps it on one line.
  */
  isOneLine?: boolean;
}

function KindOfTextLink({ kind = 'link', isOneLine = false, ...rest }: TextLinkProperties) {
  const look =
    kind === 'plain' ? ({ inherit: true, c: 'inherit', underline: 'never' } as const) : {};
  return <Anchor {...look} {...(isOneLine ? { style: { whiteSpace: 'nowrap' } } : {})} {...rest} />;
}

/**
Words that go somewhere. Give it the router's link with `component={Link}`
and `to`. A whole box that goes somewhere is a `Panel` with the same props.
*/
export const TextLink = createPolymorphicComponent<'a', TextLinkProperties>(KindOfTextLink);
