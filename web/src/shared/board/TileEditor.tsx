import { Box } from '@mantine/core';
import { useState } from 'react';
import { Dialog, pick, Text } from '@/shared/ds';
import { FrameContext } from './frame';
import type { Frame, TileBox } from './frame';
import classes from './TileEditor.module.css';
import { TilePreview } from './TilePreview';
import type { Placement, Widget } from './widget';

interface TileEditorProperties {
  widget: Widget;
  /**
  The tile being set, as the board holds it.
  */
  frame: Frame;
  /**
  How big the tile is on the board. It is drawn here the same size.
  */
  box?: TileBox;
  /**
  Keeps the new settings with the tile.
  */
  onSave: (settings: unknown) => void;
  onClose: () => void;
}

/**
One tile, taken off the board to be set: the tile itself, the size it is on
the board, beside what can be changed about it. It redraws as each answer
is given, so a parent sees what they are choosing before it is kept. Saving
keeps it and goes back to the board; leaving any other way keeps nothing.
*/
export function TileEditor({ widget, frame, box, onSave, onClose }: TileEditorProperties) {
  const [draft, setDraft] = useState<{ settings: unknown }>();
  const drawn: Placement =
    draft === undefined ? frame.placement : { ...frame.placement, settings: draft.settings };
  return (
    <Dialog opened onClose={onClose} title={`Set up a tile: ${widget.name}`} size="auto" centered>
      <Box className={pick(classes, 'editor')}>
        <Box className={pick(classes, 'stage')}>
          <TilePreview
            widget={widget}
            placement={drawn}
            personId={frame.personId}
            {...(frame.isParentsBoard && { isParentsBoard: true })}
            {...(box && { box })}
          />
        </Box>
        <Box className={pick(classes, 'form')}>
          <Text tone="quiet">The tile changes as you choose. Nothing is kept until you save.</Text>
          <FrameContext value={frame}>
            {widget.renderSettings?.(
              frame.placement,
              (next) => {
                onSave(next);
                onClose();
              },
              (next) => {
                setDraft({ settings: next });
              },
              onClose,
            )}
          </FrameContext>
        </Box>
      </Box>
    </Dialog>
  );
}
