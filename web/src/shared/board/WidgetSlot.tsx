import { TileFrameContext } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { useRegistry } from './registry';

interface WidgetSlotProperties {
  /**
  The widget's id: "chores.week". It may belong to any module.
  */
  widget: string;
  /**
  Draw only what is in the tile, for a widget placed inside a tile of the screen's own.
  */
  isEmbedded?: boolean;
  size?: TileSize;
  settings?: unknown;
}

/**
One widget in a fixed place on a screen that is not a board: how a screen
shows something another module owns without importing it. When that module
is switched off, nothing is drawn.
*/
export function WidgetSlot({
  widget: id,
  isEmbedded = false,
  size,
  settings,
}: WidgetSlotProperties) {
  const widget = useRegistry().widget(id);
  if (!widget) return null;
  const shape = size ?? widget.sizes[0];
  const drawn = widget.render({
    id,
    widget: id,
    size: shape,
    ...(settings !== undefined && { settings }),
  });
  return isEmbedded ? (
    <TileFrameContext value={{ size: shape, isEmbedded: true }}>{drawn}</TileFrameContext>
  ) : (
    drawn
  );
}
