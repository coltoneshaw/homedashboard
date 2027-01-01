import { Group, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import type { Goal, GoalTrack } from '@/lib/wire';
import { PersonAvatar, pick, PressRow, ReadWords, Text, Tile, Title } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import classes from './GoalCard.module.css';
import { GoalStatus } from './GoalStatus';

interface GoalCardContentProperties {
  title: string;
  /**
  What ends the faces row, such as the status word.
  */
  aside?: ReactNode;
  /**
  A larger title and faces, for a glance tile with room.
  */
  isRoomy?: boolean;
  /**
  Whose goal it is. Leave empty for a whole-family goal.
  */
  owners: readonly { name: string; color: string }[];
  /**
  One line of where it stands: "12 of 20 books". Never an amount of money. Leave out when the drawing says it all.
  */
  standing?: string;
  /**
  Opens the goal. With it, the whole tile is tappable.
  */
  onOpen?: () => void;
  /**
  The goal's drawing: a GoalDrawing.
  */
  children?: ReactNode;
  /**
  Holds the title to one line when the tile has no room for more. Only with
  `onOpen`: the whole tile opens the goal, where the title is whole.
  */
  isTitleShort?: boolean;
}

/**
What goes inside a goal's tile: whose it is, its name, where it stands and
its drawing. Used by GoalCard, and by a board's goal tile, which brings its
own container.
*/
export function GoalCardContent({
  title,
  owners,
  standing,
  onOpen,
  children,
  isTitleShort = false,
  aside,
  isRoomy = false,
}: GoalCardContentProperties) {
  const isShort = isTitleShort && onOpen !== undefined;
  // A tile that opens the goal shows the title whole there, at one line or two.
  const heading = (
    <Title order={isRoomy ? 3 : 4} lineClamp={isShort ? 1 : 2} isWholeOnTap={onOpen !== undefined}>
      <ReadWords says={title} name={title}>
        {title}
      </ReadWords>
    </Title>
  );
  const titled = onOpen ? (
    <PressRow className={pick(classes, 'open')} aria-label={`Open ${title}`} onClick={onOpen}>
      {heading}
    </PressRow>
  ) : (
    heading
  );
  const faces = owners.map((owner) => (
    <PersonAvatar
      key={owner.name}
      name={owner.name}
      color={owner.color}
      size={isRoomy ? 'md' : 'sm'}
    />
  ));
  // The title starts under the faces, at the left edge, so titles line up; the status word ends that row.
  return (
    <>
      {owners.length > 0 || aside ? (
        <Group gap="xs" wrap="nowrap" justify="space-between" miw={0}>
          <Group gap="xs" wrap="nowrap">
            {faces}
          </Group>
          {aside}
        </Group>
      ) : null}
      {titled}
      {standing ? (
        <Text size="sm" tone="quiet">
          {standing}
        </Text>
      ) : null}
      {children}
    </>
  );
}

interface GoalCardProperties extends Omit<GoalCardContentProperties, 'title'> {
  goal: Goal;
  /**
  The number the tile shows: one of the goal's tracks.
  */
  track: GoalTrack;
  /**
  The tile's shape in a TileGrid. A chart wants "2x2" or "2x1"; a bar or a few boxes fit "1x1".
  */
  size?: TileSize;
}

/**
One goal as a tile: what it is, whose it is, how it is going, and its
drawing. A family goal sits on yellow. On a board the family can arrange,
use the goals module's tile instead, which adds the settings and the
arranging controls.
*/
export function GoalCard({ goal, track, size, ...content }: GoalCardProperties) {
  return (
    <Tile
      label={goal.containerPath.at(-1)?.name ?? ''}
      tone={content.owners.length === 0 ? 'sun' : 'plain'}
      {...(size ? { size } : {})}
      actions={<GoalStatus track={track} />}
    >
      <GoalCardContent title={goal.title} {...content} />
    </Tile>
  );
}
