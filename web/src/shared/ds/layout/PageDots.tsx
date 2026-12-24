import { Stack, UnstyledButton } from '@mantine/core';
import type { KeyboardEvent } from 'react';
import { pick } from '../internal/pick';
import classes from './PageDots.module.css';

interface PageDotsProperties {
  /**
  How many pages there are.
  */
  count: number;
  /**
  The page showing, from 0.
  */
  at: number;
  /**
  Goes to a page, from 0.
  */
  onGo: (page: number) => void;
}

/**
One dot a page, in a column, the page showing a longer dash in the theme's active
color. Each dot is a button named "Page 2 of 3" with a touch-sized hit area
round a small dot. On a dot, Page Up and Page Down or the arrow keys go to
the page before or after.
*/
export function PageDots({ count, at, onGo }: PageDotsProperties) {
  const step = (event: KeyboardEvent) => {
    const by = { PageDown: 1, ArrowDown: 1, ArrowRight: 1, PageUp: -1, ArrowUp: -1, ArrowLeft: -1 }[
      event.key
    ];
    if (by === undefined) return;
    event.preventDefault();
    const next = Math.min(count - 1, Math.max(0, at + by));
    if (next !== at) onGo(next);
  };
  return (
    <Stack gap={0} role="group" aria-label="Pages" onKeyDown={step}>
      {Array.from({ length: count }, (_, page) => (
        <UnstyledButton
          key={page}
          className={pick(classes, 'hit')}
          aria-label={`Page ${String(page + 1)} of ${String(count)}`}
          aria-current={page === at ? 'page' : undefined}
          onClick={() => {
            onGo(page);
          }}
        >
          <span className={pick(classes, 'dot')} data-on={page === at || undefined} />
        </UnstyledButton>
      ))}
    </Stack>
  );
}
