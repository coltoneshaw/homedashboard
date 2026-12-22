import { Box, Group, Stack, VisuallyHidden } from '@mantine/core';
import { use, useId, useState } from 'react';
import type { ComponentProps, ReactNode } from 'react';
import { Link } from 'react-router';
import { Badge } from '../base/Badge';
import { Text } from '../base/Text';
import { TextLink } from '../base/TextLink';
import { pick } from '../internal/pick';
import { PersonAvatar } from '../people/PersonAvatar';
import classes from './ScrollList.module.css';
import { TileFrameContext } from './tileFrame';

const names = new Intl.ListFormat(undefined, { type: 'conjunction' });

type BadgeTone = NonNullable<ComponentProps<typeof Badge<'div'>>['tone']>;

/**
One row: whose it is, what it is called, and what more there is to say.
*/
interface ScrollListRow {
  id: string;
  /**
  Whose it is, as faces. Each person's colour is theirs, as stored.
  */
  people?: readonly { name: string; color: string }[];
  name: string;
  badge?: { tone: BadgeTone; label: string };
  /**
  A few quiet words under the name: "Due Friday".
  */
  words?: string;
  /**
  Something to press at the end of the row.
  */
  control?: ReactNode;
}

/**
Rows under one heading.
*/
interface ScrollListGroup {
  heading: string;
  /**
  Makes the heading a link.
  */
  href?: string;
  rows: readonly ScrollListRow[];
}

interface ScrollListProperties {
  /**
  Names the region: "Everything in here".
  */
  label: string;
  /**
  How many rows there are in all; said in the heading and to a screen reader.
  */
  count: number;
  /**
  A change returns the list to the top.
  */
  resetKey?: string;
  groups: readonly ScrollListGroup[];
  /**
  Drawn after the last row: a quiet line.
  */
  footer?: ReactNode;
}

/**
Rows under group headings, any number of them, scrolling inside one tile.
The list's own heading (what it is and how many) stays put and the groups
scroll under it; the bottom edge fades while there is more below. The
scrolling box keeps a finger's scroll to itself, so the board behind never
moves, and while the tile is being arranged nothing in it can be pressed.
Reach for it when a tile has more rows than it has room for.
*/
export function ScrollList({ label, count, resetKey, groups, footer }: ScrollListProperties) {
  const isArranging = use(TileFrameContext)?.arranging !== undefined;
  const countId = useId();
  const [isMoreBelow, setIsMoreBelow] = useState(false);

  // Watches the end of the rows from inside the box: while the end is out of
  // sight there is more below. jsdom has no IntersectionObserver, and with
  // none there is no fade.
  const watch = (box: HTMLDivElement) => {
    const end = box.lastElementChild;
    // Always hands back a cleanup, so React never calls this again with null.
    if (!end || !('IntersectionObserver' in globalThis)) return () => undefined;
    const observer = new IntersectionObserver(
      ([entry]) => {
        setIsMoreBelow(entry !== undefined && !entry.isIntersecting);
      },
      { root: box },
    );
    observer.observe(end);
    return () => {
      observer.disconnect();
    };
  };

  return (
    <Stack gap="sm" className={pick(classes, 'list')} inert={isArranging}>
      <Group justify="space-between" wrap="nowrap" aria-hidden>
        <Text kind="label">{label}</Text>
        <Text kind="strong" tone="quiet">
          {count}
        </Text>
      </Group>
      <VisuallyHidden id={countId}>{`${String(count)} in all`}</VisuallyHidden>
      <Box
        // A new key is a new box, and a new box starts at the top.
        key={resetKey}
        ref={watch}
        className={pick(classes, 'box')}
        mod={{ more: isMoreBelow }}
        role="region"
        aria-label={label}
        aria-describedby={countId}
        // A box that scrolls takes focus, or a keyboard cannot scroll it.
        tabIndex={0}
      >
        <Stack gap="md">
          {groups
            .filter((group) => group.rows.length > 0)
            .map((group) => (
              <Stack key={group.heading} gap="xs">
                <Text kind="label" component="h3" m={0}>
                  {group.href === undefined ? (
                    group.heading
                  ) : (
                    <TextLink component={Link} to={group.href} kind="plain">
                      {group.heading}
                    </TextLink>
                  )}
                </Text>
                <Stack component="ul" gap="xs" className={pick(classes, 'rows')}>
                  {group.rows.map((row) => (
                    <Group key={row.id} component="li" wrap="nowrap" gap="sm">
                      {row.people && row.people.length > 0 ? (
                        // The faces are one picture, named for whose the row is.
                        <Group
                          gap={0}
                          wrap="nowrap"
                          role="img"
                          aria-label={names.format(row.people.map((person) => person.name))}
                        >
                          {row.people.map((person) => (
                            <PersonAvatar
                              key={person.name}
                              name={person.name}
                              color={person.color}
                              size="sm"
                            />
                          ))}
                        </Group>
                      ) : null}
                      <Stack gap={0} flex={1} className={pick(classes, 'name')}>
                        <Group gap="xs" wrap="nowrap">
                          <Text kind="strong" truncate>
                            {row.name}
                          </Text>
                          {row.badge ? (
                            <Badge tone={row.badge.tone} size="sm">
                              {row.badge.label}
                            </Badge>
                          ) : null}
                        </Group>
                        {row.words === undefined ? null : (
                          <Text size="sm" tone="quiet" truncate>
                            {row.words}
                          </Text>
                        )}
                      </Stack>
                      {row.control}
                    </Group>
                  ))}
                </Stack>
              </Stack>
            ))}
          {footer === undefined ? null : (
            <Text size="sm" tone="quiet">
              {footer}
            </Text>
          )}
        </Stack>
        {/* The end of the rows, watched for the fade. */}
        <Box className={pick(classes, 'end')} aria-hidden />
      </Box>
    </Stack>
  );
}
