import { Alert } from '@mantine/core';
import type { ReactNode } from 'react';

interface CalloutProperties {
  /**
  error: something did not happen, and the sentence says why. success: it
  did. info: something worth knowing before going on.
  */
  kind: 'error' | 'success' | 'info';
  title: string;
  /**
  The sentence under the title: the server's own words for an error.
  */
  children?: ReactNode;
}

const looks = { error: { color: 'red' }, success: { color: 'green' }, info: {} } as const;

/**
A message in the flow of a page, about what the page just did or is about to
do. An error is announced as an alert, the others as a status. For a block
with nothing in it, use `Notice`; for something the family should see on the
wall, raise a notice on the server.
*/
export function Callout({ kind, title, children }: CalloutProperties) {
  return (
    <Alert {...looks[kind]} title={title} role={kind === 'error' ? 'alert' : 'status'}>
      {children}
    </Alert>
  );
}
