import { Alert } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick } from '../internal/pick';
import classes from './Callout.module.css';

interface CalloutProperties {
  /**
  error: something did not happen, and the sentence says why. success: it
  did. info: something worth knowing before going on. attention: something
  to deal with first ("3 to buy"). family: good news for everyone ("Ready to
  cook").
  */
  kind: 'error' | 'success' | 'info' | 'attention' | 'family';
  title: string;
  /**
  A picture of what it is about, before the title.
  */
  icon?: ReactNode;
  /**
  The sentence under the title: the server's own words for an error.
  */
  children?: ReactNode;
}

const calloutClasses = {
  root: pick(classes, 'root'),
  title: pick(classes, 'title'),
  message: pick(classes, 'message'),
};

const looks = {
  error: { color: 'red' },
  success: { color: 'green' },
  info: {},
  attention: { color: 'coral' },
  family: { color: 'sun' },
} as const;

/**
A message in the flow of a page, about what the page just did or is about to
do. An error is announced as an alert, the others as a status. For a block
with nothing in it, use `Notice`; for something the family should see on the
wall, raise a notice on the server. On a touch screen and at the wall its words
are a step larger, like a row; under a mouse it stays compact (Callout.module.css).
*/
export function Callout({ kind, title, icon, children }: CalloutProperties) {
  return (
    <Alert
      {...looks[kind]}
      classNames={calloutClasses}
      title={title}
      role={kind === 'error' ? 'alert' : 'status'}
      {...(icon ? { icon } : {})}
    >
      {children}
    </Alert>
  );
}
