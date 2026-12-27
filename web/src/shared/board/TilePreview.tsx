import { Box } from '@mantine/core';
import type { ReactNode } from 'react';
import { pick, TileFrameContext, tileSpan } from '@/shared/ds';
import { FrameContext, framedSubject } from './frame';
import type { BoardSubject, Frame, TileBox } from './frame';
import classes from './TilePreview.module.css';
import type { Placement, Widget } from './widget';

const nothing = () => undefined;

interface TilePreviewProperties {
  widget: Widget;
  /**
  The tile to draw: its shape and its settings.
  */
  placement: Placement;
  /**
  The one thing the board is for, as the board would hand it to the tile.
  */
  subject: BoardSubject | undefined;
  /**
  Small, for a gallery of many. Left out, the size it is on the wall.
  */
  isSmall?: boolean;
  /**
  Draw the widget's made-up picture when it has one, in place of the tile itself.
  */
  isSample?: boolean;
  /**
  What to draw in the tile's place, at the tile's size: a card that makes a new thing.
  */
  face?: ReactNode;
  /**
  Exactly this big, in place of the size its shape gives: the tile as it is on the board.
  */
  box?: TileBox;
}

/**
A tile drawn off its board, in its shape: the picture in the gallery, and
the tile a parent is setting. It is only a picture: nothing in it can be pressed.
*/
export function TilePreview({
  widget,
  placement,
  subject,
  isSmall = false,
  isSample = false,
  box,
  face,
}: TilePreviewProperties) {
  const shape = tileSpan(placement.size);
  const frame: Frame = {
    placement,
    sizes: widget.sizes,
    ...framedSubject(subject),
    isArranging: false,
    onResize: nothing,
    onTimes: nothing,
  };
  return (
    <Box
      className={pick(classes, 'preview')}
      mod={{ compact: isSmall }}
      __vars={{
        '--cols': String(shape.cols),
        '--rows': String(shape.rows),
        ...(box && { '--box-width': `${box.width}px`, '--box-height': `${box.height}px` }),
      }}
      inert
    >
      <FrameContext value={frame}>
        <TileFrameContext value={undefined}>
          {face ??
            (isSample ? widget.renderPreview?.(placement) : undefined) ??
            widget.render(placement)}
        </TileFrameContext>
      </FrameContext>
    </Box>
  );
}
