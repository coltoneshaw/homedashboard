import { Box, Divider, Popover, SimpleGrid, Stack, UnstyledButton } from '@mantine/core';
import { useMediaQuery, useWindowEvent } from '@mantine/hooks';
import type { MouseEvent, ReactNode } from 'react';
import { Link } from 'react-router';
import { BottomSheet } from '../base/BottomSheet';
import { Button } from '../base/Button';
import { Icon } from '../base/Icon';
import type { IconPicture } from '../base/Icon';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { CountDot } from './CountDot';
import classes from './Dock.module.css';

/**
One entry under More: a page, or a button when it has `onPress`.
*/
export interface MoreEntry {
  to: string;
  label: string;
  icon: IconPicture;
  count?: number;
  onPress?: () => void;
}

interface MoreMenuProperties {
  /**
  The dock's More button, which opens and closes the menu.
  */
  face: ReactNode;
  opened: boolean;
  onClose: () => void;
  entries: readonly MoreEntry[];
  /**
  The page shown now, marked in the menu.
  */
  active?: string;
  /**
  Whoever is signed in: their pages with a count come first, by name.
  */
  forName?: string;
  /**
  What goes under the line after the buttons: the voice buttons when they
  folded, and what the person can set here (phone notices).
  */
  more: readonly ReactNode[];
}

/**
The dock's More: the pages that did not fit, four across with the icon over
one word and the count on the icon, then a line and the buttons. Whoever is
signed in sees their pages with a count first, as big rows. Under 600 pixels
wide (37.5em) it is a bottom sheet like Add's; wider, the same grid in a box
above More. Picking anything closes it, and so does Escape wherever the
focus is.
*/
export function MoreMenu({
  face,
  opened,
  onClose,
  entries,
  active,
  forName,
  more,
}: MoreMenuProperties) {
  const isPhone = useMediaQuery('(max-width: 37.49em)', false, { getInitialValueInEffect: false });
  useWindowEvent('keydown', (event) => {
    if (opened && event.key === 'Escape') onClose();
  });
  const buttons = entries.filter((entry) => entry.onPress !== undefined);
  const pages = entries.filter((entry) => entry.onPress === undefined);
  const mine = forName === undefined ? [] : pages.filter((entry) => (entry.count ?? 0) > 0);
  const rest = pages.filter((entry) => !mine.includes(entry));
  const below = [...buttons.map((entry) => row(entry, active)), ...more];
  const body = (
    <Stack gap="md" onClick={closeOnPick(onClose)}>
      {mine.length > 0 ? (
        <Stack gap="xs">
          <Text size="sm" kind="strong" tone="quiet">
            {`For ${forName ?? ''}`}
          </Text>
          {mine.map((entry) => row(entry, active))}
        </Stack>
      ) : null}
      {rest.length > 0 ? (
        <SimpleGrid cols={4} spacing="xs" verticalSpacing="xs">
          {rest.map((entry) => tile(entry, active))}
        </SimpleGrid>
      ) : null}
      {below.length > 0 && mine.length + rest.length > 0 ? <Divider /> : null}
      {below.length > 0 ? <Stack gap="sm">{below}</Stack> : null}
    </Stack>
  );
  if (isPhone)
    return (
      <>
        {face}
        <BottomSheet opened={opened} onClose={onClose} title="More">
          {body}
        </BottomSheet>
      </>
    );
  return (
    <Popover position="top-end" shadow="md" withinPortal opened={opened} onClose={onClose}>
      <Popover.Target>{face}</Popover.Target>
      {/* A long list scrolls inside the window instead of running off its top. */}
      <Popover.Dropdown className={pick(classes, 'moreList')} aria-label="More">
        <Box className={pick(classes, 'moreBox')}>{body}</Box>
      </Popover.Dropdown>
    </Popover>
  );
}

/**
What is picked from More has done its job: the menu goes, so it never covers
what that opens.
*/
function closeOnPick(onClose: () => void) {
  return (event: MouseEvent) => {
    if (event.target instanceof Element && event.target.closest('button, a')) onClose();
  };
}

/**
A page's icon with its count at the top right corner, beside the icon as on
the dock, so the icon stays whole.
*/
function countedIcon(entry: MoreEntry, size: 'md' | 'lg') {
  return (
    <CountDot count={entry.count ?? 0}>
      {/* Room for the dot (22 px, 4 px in from the corner) right of the icon. */}
      <Box pt="sm" pr="lg" pl={size === 'lg' ? 'lg' : 0}>
        <Icon of={entry.icon} size={size} />
      </Box>
    </CountDot>
  );
}

/**
What a page with a count is called aloud: its word and how many want a look.
*/
function lookWords(entry: MoreEntry): string | undefined {
  return (entry.count ?? 0) > 0 ? `${entry.label}, ${String(entry.count)} to look at` : undefined;
}

/**
A page in the grid: its icon over its word, its count on the icon.
*/
function tile(entry: MoreEntry, active: string | undefined) {
  return (
    <UnstyledButton
      key={entry.to}
      component={Link}
      to={entry.to}
      className={pick(classes, 'moreTile')}
      aria-current={entry.to === active ? 'page' : undefined}
      aria-label={lookWords(entry)}
    >
      {countedIcon(entry, 'lg')}
      <Text size="md" inherit={false} className={pick(classes, 'label')}>
        {entry.label}
      </Text>
    </UnstyledButton>
  );
}

/**
A big row: a page with a count for whoever is signed in, or a button.
*/
function row(entry: MoreEntry, active: string | undefined) {
  const shared = {
    kind: 'quiet',
    size: 'lg',
    justify: 'start',
    fullWidth: true,
    leftSection: countedIcon(entry, 'md'),
    'aria-current': entry.to === active ? 'page' : undefined,
    'aria-label': lookWords(entry),
  } as const;
  return entry.onPress ? (
    <Button key={entry.to} {...shared} onClick={entry.onPress}>
      {entry.label}
    </Button>
  ) : (
    <Button key={entry.to} {...shared} component={Link} to={entry.to}>
      {entry.label}
    </Button>
  );
}
