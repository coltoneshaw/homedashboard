import { Box, Button, Group, Text } from '@mantine/core';
import { useState } from 'react';
import type { ComponentProps } from 'react';
import { pick, Tile, TileFrameContext, TileGrid } from '@/shared/ds';
import type { TileFrame } from '@/shared/ds';
import { MoveControls, ResizeCorner } from './ArrangeControls';
import type { BoardLayout } from './boardStore';
import classes from './Board.module.css';
import { FrameContext } from './frame';
import type { Frame } from './frame';
import { useRegistry } from './registry';
import type { Placement, Widget } from './widget';

interface BoardProperties {
  /**
  The board's tiles and what arranging can do to them: a `useBoardLayout`.
  */
  layout: BoardLayout;
  /**
  A parent is arranging: tiles show their move, resize and remove controls
  and can be dragged, and what is not on the board is offered.
  */
  isArranging?: boolean;
  /**
  The person the board is for, passed to every widget on it.
  */
  personId?: number;
  /**
  The widgets a parent may add here, by id. Left out, every widget there is.
  */
  palette?: readonly string[];
  /**
  fit: the rows share the height of the screen, for a board that never
  scrolls. unit: every row is one unit tall and the board scrolls.
  */
  rows?: 'fit' | 'unit';
  /**
  How many cells across, by screen width, for a board laid out for a
  particular grid. The wall is always six.
  */
  columns?: ComponentProps<typeof TileGrid>['columns'];
}

type Drag = NonNullable<TileFrame['arranging']>['drag'];

/**
One tile's place on the board. A tile whose choice has gone (the goal was
removed) is left off. The first Tile the widget draws takes the place's
shape and, while arranging, its controls.
*/
function Slot({ widget, frame, drag }: { widget: Widget; frame: Frame; drag: Drag }) {
  const choices = widget.useChoices();
  if (choices.every((choice) => choice.id !== frame.placement.id)) return null;
  const place: TileFrame = {
    size: frame.placement.size,
    ...(frame.isArranging && {
      arranging: {
        drag,
        controls: (name) => <MoveControls frame={frame} name={name} />,
        corner: (name) => <ResizeCorner frame={frame} name={name} />,
      },
    }),
  };
  return (
    <FrameContext value={frame}>
      <TileFrameContext value={place}>{widget.render(frame.placement)}</TileFrameContext>
    </FrameContext>
  );
}

/**
What one widget could still put on the board, as buttons.
*/
function Offers({ widget, layout }: { widget: Widget; layout: BoardLayout }) {
  const [first] = widget.sizes;
  return widget
    .useChoices()
    .filter((choice) => !layout.has(choice.id))
    .map((choice) => (
      <Button
        key={choice.id}
        variant="default"
        size="compact-sm"
        aria-label={`Put ${choice.label} on this page`}
        onClick={() => {
          layout.add({
            id: choice.id,
            widget: widget.id,
            size: choice.size ?? first,
            ...(choice.settings !== undefined && { settings: choice.settings }),
          });
        }}
      >
        {choice.label}
      </Button>
    ));
}

/**
A dashboard: the tiles of a layout on one even grid. Each tile is drawn by
the widget it names, in the shape the layout gives it. The board knows
nothing about what is inside a tile, and a widget knows nothing about the
board beyond the shape it was given.
*/
export function Board({
  layout,
  isArranging = false,
  personId,
  palette,
  rows = 'unit',
  columns = { base: 1, sm: 2, md: 3, xl: 4 },
}: BoardProperties) {
  const registry = useRegistry();
  const [draggedId, setDraggedId] = useState<string>();
  const { items } = layout;
  const offered = registry.widgets.filter(
    (widget) =>
      (!palette || palette.includes(widget.id)) && (!widget.isPersonal || personId !== undefined),
  );

  const dragOf = (placement: Placement): Drag => ({
    draggable: true,
    onDragStart: () => {
      setDraggedId(placement.id);
    },
    onDragOver: (event) => {
      event.preventDefault();
    },
    onDrop: () => {
      if (draggedId) layout.moveBefore(draggedId, placement.id);
      setDraggedId(undefined);
    },
    onDragEnd: () => {
      setDraggedId(undefined);
    },
  });

  const frameOf = (placement: Placement, index: number, widget: Widget): Frame => {
    const before = items[index - 1];
    const after = items[index + 1];
    return {
      placement,
      sizes: widget.sizes,
      ...(personId !== undefined && { personId }),
      isArranging,
      ...(before && {
        onBack: () => {
          layout.moveBefore(placement.id, before.id);
        },
      }),
      ...(after && {
        onForward: () => {
          layout.moveBefore(placement.id, items[index + 2]?.id);
        },
      }),
      onResize: (size) => {
        layout.resize(placement.id, size);
      },
      ...(!layout.isFollowing && {
        onRemove: () => {
          layout.remove(placement.id);
        },
      }),
    };
  };

  return (
    <>
      {isArranging ? (
        <Text fw={700}>
          Drag a tile to move it, drag its corner to resize it, or use the arrows. The sliders
          button changes how it is drawn.
        </Text>
      ) : null}
      <TileGrid columns={columns} wallColumns={6} rows={rows === 'fit' ? 'fit' : 'fixed'}>
        {items.map((placement, index) => {
          const widget = registry.widget(placement.widget);
          // A tile from a module that is switched off is skipped, and kept in the layout.
          return widget ? (
            <Slot
              key={placement.id}
              widget={widget}
              frame={frameOf(placement, index, widget)}
              drag={dragOf(placement)}
            />
          ) : null;
        })}
        {isArranging && !layout.isFollowing ? (
          <Box className={pick(classes, 'offers')}>
            <Tile tone="empty" label="Not on this page" hint="Tap to put one back" size="2x1">
              <Group gap="xs">
                {offered.map((widget) => (
                  <Offers key={widget.id} widget={widget} layout={layout} />
                ))}
              </Group>
            </Tile>
          </Box>
        ) : null}
      </TileGrid>
    </>
  );
}
