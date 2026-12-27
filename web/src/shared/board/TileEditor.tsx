import { Box } from '@mantine/core';
import { useState } from 'react';
import type { Schedule } from '@/lib/wire';
import { Button, Dialog, pick, Text } from '@/shared/ds';
import { ScheduleDialog } from './ScheduleDialog';
import { FrameContext } from './frame';
import type { Frame, TileBox } from './frame';
import classes from './TileEditor.module.css';
import { TilePreview } from './TilePreview';
import type { Placement, TileWhen, Widget } from './widget';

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
  /**
  Every tile on the board, for choosing what shows while this one is off.
  */
  tiles: readonly { id: string; name: string; schedule?: Schedule }[];
  /**
  Keeps when the tile shows and the number it shows only when, or with
  neither given makes it always shown.
  */
  onSchedule: (when: TileWhen) => void;
  onClose: () => void;
}

/**
One tile, taken off the board to be set: the tile itself, the size it is on
the board, beside what can be changed about it. It redraws as each answer
is given, so a parent sees what they are choosing before it is kept. Saving
keeps it and goes back to the board; leaving any other way keeps nothing.
*/
export function TileEditor({
  widget,
  frame,
  box,
  onSave,
  tiles,
  onSchedule,
  onClose,
}: TileEditorProperties) {
  const [draft, setDraft] = useState<{ settings: unknown }>();
  const [isTiming, setIsTiming] = useState(false);
  const { schedule, showWhen, shown } = frame.placement;
  const drawn: Placement =
    draft === undefined ? frame.placement : { ...frame.placement, settings: draft.settings };
  return (
    <Dialog opened onClose={onClose} title={`Set up a tile: ${widget.name}`} size="auto" centered>
      <Box className={pick(classes, 'editor')}>
        <Box className={pick(classes, 'stage')}>
          <TilePreview
            widget={widget}
            placement={drawn}
            subject={frame.subject}
            {...(box && { box })}
          />
        </Box>
        <Box className={pick(classes, 'form')}>
          <Text tone="quiet">The tile changes as you choose. Nothing is kept until you save.</Text>
          <Button
            kind="quiet"
            onClick={() => {
              setIsTiming(true);
            }}
          >
            When should this show?
          </Button>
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
      {isTiming ? (
        <ScheduleDialog
          subject={tiles.find((tile) => tile.id === frame.placement.id)?.name ?? widget.name}
          kind="tile"
          {...(schedule && { schedule })}
          {...(showWhen && { showWhen })}
          {...(shown && { shown })}
          selfId={frame.placement.id}
          tiles={tiles}
          onSave={(when) => {
            onSchedule(when);
            setIsTiming(false);
          }}
          onClose={() => {
            setIsTiming(false);
          }}
        >
          <TilePreview
            widget={widget}
            placement={drawn}
            subject={frame.subject}
            {...(box && { box })}
          />
        </ScheduleDialog>
      ) : null}
    </Dialog>
  );
}
