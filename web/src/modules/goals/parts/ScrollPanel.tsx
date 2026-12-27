import { Box, Stack } from '@mantine/core';
import { IconChevronDown } from '@tabler/icons-react';
import { useRef, useState, type ReactNode } from 'react';
import { Button, Icon, pick } from '@/shared/ds';
import classes from './ScrollPanel.module.css';

/**
A list that takes the height its panel has left and scrolls inside it. While
rows are below the edge it says so with a More button that reads across a room,
and a press moves the list on by most of its height. Where the page is stacked
the list is as long as it needs and the end is always in sight, so nothing shows.
*/
export function ScrollPanel({ label, children }: { label: string; children: ReactNode }) {
  const scroller = useRef<HTMLDivElement>(null);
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
        setMore(entry !== undefined && !entry.isIntersecting);
      },
      { root: box },
    );
    observer.observe(end);
    return () => {
      observer.disconnect();
    };
  };

  return (
    <Box className={pick(classes, 'panel')}>
      <Box
        ref={watch}
        className={pick(classes, 'list')}
        mod={{ more: isMore }}
        role="region"
        aria-label={label}
        // A box that scrolls takes focus, or a keyboard cannot scroll it.
        tabIndex={0}
      >
        <Stack gap="md">{children}</Stack>
        {/* The end of the rows, watched for the button. */}
        <Box className={pick(classes, 'end')} aria-hidden />
      </Box>
      {isMore && (
        <Box className={pick(classes, 'more')}>
          <Button
            kind="soft"
            size="lg"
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
