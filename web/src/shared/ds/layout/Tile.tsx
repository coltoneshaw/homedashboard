import { ActionIcon, Group, Indicator, Paper, Stack, Text, VisuallyHidden } from '@mantine/core';
import { IconArrowsMaximize } from '@tabler/icons-react';
import type { PaperProps } from '@mantine/core';
import type { ComponentProps, ReactNode } from 'react';
import { pick } from '../internal/pick';
import classes from './Tile.module.css';
import { tileSpan } from './tileSize';
import type { TileSize } from './tileSize';

const variants = {
  plain: 'surface',
  quiet: 'lane',
  dark: 'contrast',
  sun: 'accent',
  empty: 'dashed',
} as const;

interface TileProperties extends Pick<PaperProps, 'h'> {
  /**
  The small capital label at the top: "Everyone's day".
  */
  label?: string;
  /**
  A quiet hint opposite the label: "Tap to tick".
  */
  hint?: string;
  /**
  The background. plain: white with the outline. quiet: a soft panel with no
  outline, for supporting detail. dark: the one loud tile on a screen. sun:
  the family yellow, for today or tonight. empty: dashed, nothing here yet.
  */
  tone?: keyof typeof variants;
  /**
  A person's colour as the background, for a tile that belongs to them. Wins over tone.
  */
  color?: string;
  /**
  Lifts the tile with the hard shadow. One or two per screen.
  */
  isRaised?: boolean;
  /**
  Opens the full-screen version of this tile. Shows the expand button by
  the label; give the tile a label so the button has something to name.
  */
  onOpen?: () => void;
  /**
  A notification: how many things need attention that the tile does not
  already show. Not a tally of rows listed right there. Above zero shows
  the coral dot on its corner.
  */
  count?: number;
  /**
  What the count is of, read out with it: "to buy" gives "2 to buy".
  */
  countLabel?: string;
  /**
  The tile's shape inside a TileGrid, in cells across by cells down: "1x1"
  is one cell, "2x2" is two by two, "6x1" is a whole row of the wall.
  Outside a TileGrid it does nothing.
  */
  size?: TileSize;
  /**
  Small controls at the end of the label row, such as a settings button.
  */
  actions?: ReactNode;
  /**
  Drag handlers, for a screen that lets its tiles be dragged into a new order.
  */
  drag?: Pick<
    ComponentProps<'div'>,
    'draggable' | 'onDragStart' | 'onDragOver' | 'onDrop' | 'onDragEnd'
  >;
  children: ReactNode;
}

/**
The container every area of a wall screen sits in. It owns the outside:
the outline, the background, the shape, and the coral count that says
something in it still needs doing. What goes inside is up to the content.
*/
export function Tile({
  label,
  hint,
  tone = 'plain',
  color,
  isRaised = false,
  onOpen,
  count = 0,
  countLabel = 'to do',
  size,
  actions,
  drag,
  h = '100%',
  children,
}: TileProperties) {
  return (
    <Indicator
      color="coral"
      label={count}
      disabled={count <= 0}
      className={pick(classes, 'tile')}
      h={h}
      {...(size
        ? {
            mod: { sized: true },
            __vars: {
              '--tile-cols': String(tileSpan(size).cols),
              '--tile-rows': String(tileSpan(size).rows),
            },
          }
        : {})}
      {...drag}
    >
      <Paper
        p="lg"
        h="100%"
        variant={color ? 'fill' : variants[tone]}
        {...(color ? { bg: color } : {})}
        {...(isRaised && tone !== 'dark' ? { shadow: 'md' } : {})}
      >
        <Stack gap="md" h="100%">
          {label ? (
            <Group justify="space-between" wrap="nowrap">
              <Text variant="label">{label}</Text>
              <Group gap="sm" wrap="nowrap">
                {hint ? (
                  <Text size="sm" c="dimmed">
                    {hint}
                  </Text>
                ) : null}
                {actions}
                {onOpen ? (
                  <ActionIcon
                    variant="subtle"
                    color="gray"
                    c="var(--mantine-color-text)"
                    my="calc(var(--mantine-spacing-sm) * -1)"
                    aria-label={`Open ${label} full screen`}
                    onClick={onOpen}
                  >
                    <IconArrowsMaximize aria-hidden />
                  </ActionIcon>
                ) : null}
              </Group>
            </Group>
          ) : null}
          {count > 0 ? <VisuallyHidden>{`${count} ${countLabel}`}</VisuallyHidden> : null}
          {children}
        </Stack>
      </Paper>
    </Indicator>
  );
}
