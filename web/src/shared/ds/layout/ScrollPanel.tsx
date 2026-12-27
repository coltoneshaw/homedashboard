import { Box, Stack } from '@mantine/core';
import { IconChevronDown } from '@tabler/icons-react';
import { useRef, useState, type ReactNode } from 'react';
import { Button } from '../base/Button';
import { Icon } from '../base/Icon';
import { pick } from '../internal/pick';
import classes from './ScrollPanel.module.css';

/**
A list that takes the height its panel has left and scrolls inside it. While
rows are below the edge it says so with a More button that reads across a room,
and a press moves the list on by most of its height. Where the page is stacked
the list is as long as it needs and the end is always in sight, so nothing shows.
In a tile (`isTile`) it scrolls where boards fit the window, its rows closer and
its button smaller.
*/
export function ScrollPanel({
  label,
  children,
  isTile = false,
}: {
  label: string;
  children: ReactNode;
  /**
  The list is in a tile on a board rather than a panel on a page.
  */
  isTile?: boolean;
}) {
  const scroller = useRef<HTMLDivElement>(null);
  const more = useRef<HTMLDivElement>(null);
  const [isMore, setMore] = useState(false);

  // Watches the end of the rows from inside the box: while the end is out of
  // sight there is more below. jsdom has no IntersectionObserver, and with
  // none there is no button.
  const watch = (box: HTMLDivElement) => {
    scroller.current = box;
    const end = box.lastElementChild;
    if (!end || !('IntersectionObserver' in globalThis)) return () => undefined;
    const observer = new IntersectionObserver(
      ([entry]) => {
        const isBelow = entry !== undefined && !entry.isIntersecting;
        // The button goes once the end is in sight. If it had the focus, the
        // focus moves to the list rather than falling back to the page's top.
        if (!isBelow && more.current?.contains(document.activeElement)) {
          box.focus({ preventScroll: true });
        }
        setMore(isBelow);
      },
      { root: box },
    );
    observer.observe(end);
    return () => {
      observer.disconnect();
    };
  };

  return (
    <Box className={pick(classes, 'panel')} mod={{ tile: isTile }}>
      <Box
        ref={watch}
        className={pick(classes, 'list')}
        mod={{ more: isMore }}
        role="region"
        aria-label={label}
        // A box that scrolls takes focus, or a keyboard cannot scroll it.
        tabIndex={0}
      >
        <Stack gap={isTile ? 'xs' : 'md'}>{children}</Stack>
        {/* The end of the rows, watched for the button. */}
        <Box className={pick(classes, 'end')} aria-hidden />
      </Box>
      {isMore && (
        <Box ref={more} className={pick(classes, 'more')}>
          <Button
            kind="soft"
            size={isTile ? 'sm' : 'lg'}
            leftSection={<Icon of={IconChevronDown} />}
            onClick={() => {
              const box = scroller.current;
              box?.scrollBy({ top: box.clientHeight * 0.8, behavior: 'smooth' });
            }}
          >
            More
          </Button>
        </Box>
      )}
    </Box>
  );
}
