import type { ComponentProps } from 'react';
import { TileFrameContext, TileGrid } from '@/shared/ds';
import type { TileFrame } from '@/shared/ds';
import { MoveControls, ResizeCorner } from './ArrangeControls';
import type { BoardLayout } from './boardStore';
import { FrameContext } from './frame';
import { useNotices } from './useNotices';
import type { Frame } from './frame';
import { useRegistry } from './registry';
import { useTileDrag } from './useTileDrag';
import type { Placement, Widget } from './widget';

interface BoardProperties {
  /**
  The board's tiles and what arranging can do to them: a `useBoardLayout`.
  */
  layout: BoardLayout;
  /**
  A parent is arranging: tiles show their handle and resize corner over
  themselves and can be dragged. Nothing on the board moves to make room.
  */
  isArranging?: boolean;
  /**
  The person the board is for, passed to every widget on it.
  */
  personId?: number;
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
  const notices = useNotices();
  if (choices.every((choice) => choice.id !== frame.placement.id)) return null;
  // What is up of the widget's own notice types. On one person's board,
  // only theirs and the whole family's.
  let noticed = 0;
  for (const notice of notices) {
    const isTheirs =
      frame.personId === undefined ||
      notice.personId === undefined ||
      notice.personId === frame.personId;
    if (isTheirs && widget.notices.includes(notice.type)) noticed += notice.count;
  }
  const place: TileFrame = {
    size: frame.placement.size,
    ...(noticed > 0 && { noticed }),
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
A dashboard: the tiles of a layout on one even grid. Each tile is drawn by
the widget it names, in the shape the layout gives it. The board knows
nothing about what is inside a tile, and a widget knows nothing about the
board beyond the shape it was given.
*/
export function Board({
  layout,
  isArranging = false,
  personId,
  rows = 'unit',
  columns = { base: 1, sm: 2, md: 3, xl: 4 },
}: BoardProperties) {
  const registry = useRegistry();
  const { dragOf, grabOf } = useTileDrag(layout);
  const { items } = layout;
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
      ...(widget.renderSettings && {
        settingsPanel: widget.renderSettings(placement, (next) => {
          layout.configure(placement.id, next);
        }),
      }),
      onGrab: grabOf(placement.id),
      ...(!layout.isFollowing && {
        onRemove: () => {
          layout.remove(placement.id);
        },
      }),
    };
  };

  return (
    <TileGrid columns={columns} wallColumns={6} rows={rows === 'fit' ? 'fit' : 'fixed'}>
      {items.map((placement, index) => {
        const widget = registry.widget(placement.widget);
        // A tile from a module that is switched off is skipped, and kept in the layout.
        return widget ? (
          <Slot
            key={placement.id}
            widget={widget}
            frame={frameOf(placement, index, widget)}
            drag={dragOf(placement.id)}
          />
        ) : null;
      })}
    </TileGrid>
  );
}
