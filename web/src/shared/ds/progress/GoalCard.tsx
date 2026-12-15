import { Group, UnstyledButton } from '@mantine/core';
import type { ReactNode } from 'react';
import { Text } from '../base/Text';
import { Title } from '../base/Title';
import { pick } from '../internal/pick';
import { Tile } from '../layout/Tile';
import type { TileSize } from '../layout/tileSize';
import { PersonAvatar } from '../people/PersonAvatar';
import classes from './GoalCard.module.css';
import { GoalStatus } from './GoalStatus';
import type { GoalStatusName } from './GoalStatus';

interface GoalCardContentProperties {
  title: string;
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
  children: ReactNode;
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
}: GoalCardContentProperties) {
  const heading = (
    <Title order={4} lineClamp={2}>
      {title}
    </Title>
  );
  return (
    <>
      <Group gap="sm" wrap="nowrap" align="flex-start">
        {owners.map((owner) => (
          <PersonAvatar key={owner.name} name={owner.name} color={owner.color} size="sm" />
        ))}
        {onOpen ? (
          <UnstyledButton
            className={pick(classes, 'open')}
            aria-label={`Open ${title}`}
            onClick={onOpen}
          >
            {heading}
          </UnstyledButton>
        ) : (
          heading
        )}
      </Group>
      {standing ? (
        <Text size="sm" tone="quiet">
          {standing}
        </Text>
      ) : null}
      {children}
    </>
  );
}

interface GoalCardProperties extends GoalCardContentProperties {
  /**
  The small label over the title: the part of life or the group it belongs to.
  */
  pillar: string;
  status: GoalStatusName;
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
export function GoalCard({ pillar, status, size, ...content }: GoalCardProperties) {
  return (
    <Tile
      label={pillar}
      tone={content.owners.length === 0 ? 'sun' : 'plain'}
      {...(size ? { size } : {})}
      actions={<GoalStatus status={status} />}
    >
      <GoalCardContent {...content} />
    </Tile>
  );
}
