import { Group } from '@mantine/core';
import { IconChevronDown, IconChevronUp } from '@tabler/icons-react';
import { useLayoutEffect, useState } from 'react';
import type { RefObject } from 'react';
import { Button, Icon } from '@/shared/ds';
import { useIsIdle } from './idle/idleState';

interface Where {
  /**
  Tiles wholly below what shows.
  */
  below: number;
  /**
  Whether the board has moved down from its top.
  */
  isMoved: boolean;
}

/**
A length in pixels, as a style gives it.
*/
function lengthOf(value: string): number {
  return Number(value.replace(/px$/, '')) || 0;
}

/**
How many tiles sit wholly below what the room shows, and whether it has
moved down from its top.
*/
function whereIn(room: HTMLElement): Where {
  const style = getComputedStyle(room);
  const foot = room.getBoundingClientRect().bottom - lengthOf(style.paddingBottom) - 2;
  const tiles = room.querySelectorAll(':scope [data-fill]:not([hidden]) > [data-sized]');
  const below = [...tiles].filter((tile) => tile.getBoundingClientRect().top >= foot).length;
  return { below, isMoved: room.scrollTop > 2 };
}

/**
The control under a board whose rows do not all fit its window: "+N more"
moves it down to the next rows, whole, and "Back to top" takes it back. The
board returns to its top when the wall goes idle.
*/
export function MoreRows({ room }: { room: RefObject<HTMLDivElement | null> }) {
  const [where, setWhere] = useState<Where>({ below: 0, isMoved: false });
  const isIdle = useIsIdle();
  useLayoutEffect(() => {
    const box = room.current;
    if (!box) return undefined;
    const read = () => {
      const next = whereIn(box);
      setWhere((before) =>
        before.below === next.below && before.isMoved === next.isMoved ? before : next,
      );
    };
    read();
    box.addEventListener('scroll', read, { passive: true });
    // The room, and the grid in it: a tile added, removed or resized changes
    // what is below without the room changing size.
    const sizes = new ResizeObserver(read);
    sizes.observe(box);
    const tiles = new MutationObserver(read);
    for (const grid of box.querySelectorAll(':scope [data-fill]:not([hidden])')) {
      sizes.observe(grid);
      tiles.observe(grid, { childList: true });
    }
    return () => {
      box.removeEventListener('scroll', read);
      sizes.disconnect();
      tiles.disconnect();
    };
  }, [room]);
  useLayoutEffect(() => {
    if (isIdle) room.current?.scrollTo({ top: 0 });
  }, [isIdle, room]);
  const down = () => {
    const box = room.current;
    if (!box) return;
    const top = box.getBoundingClientRect().top + lengthOf(getComputedStyle(box).paddingTop);
    // The next place the board rests, where no tile is cut.
    const next = [...box.querySelectorAll<HTMLElement>('[data-rest]')].find(
      (line) => line.getBoundingClientRect().top > top + 2,
    );
    next?.scrollIntoView({ block: 'start', behavior: 'smooth' });
  };
  const up = () => {
    room.current?.scrollTo({ top: 0, behavior: 'smooth' });
  };
  return (
    <Group gap="sm" justify="center" data-more-rows="">
      {where.isMoved ? (
        <Button kind="soft" size="md" onClick={up} leftSection={<Icon of={IconChevronUp} />}>
          Back to top
        </Button>
      ) : null}
      {where.below > 0 ? (
        <Button kind="soft" size="md" onClick={down} leftSection={<Icon of={IconChevronDown} />}>
          {`+${String(where.below)} more`}
        </Button>
      ) : null}
    </Group>
  );
}
