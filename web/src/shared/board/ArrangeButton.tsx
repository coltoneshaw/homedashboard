import { Box, VisuallyHidden } from '@mantine/core';
import { useState } from 'react';
import { IconGridDots, IconLayoutDashboard, IconPlus } from '@tabler/icons-react';
import { Badge, Button, IconButton, Icon } from '@/shared/ds';
import type { BoardLayout } from './boardStore';
import { useRegistry } from './registry';
import { GridPicker } from './GridPicker';
import { TilePicker } from './TilePicker';
import { useAskParent } from './useAskParent';
import { useLeave, useScreenLock } from './useScreenLock';
import type { Widget } from './widget';

interface ArrangeButtonProperties {
  isArranging: boolean;
  onChange: (isArranging: boolean) => void;
  /**
  The board being arranged, so tiles can be added to it from here.
  */
  layout: BoardLayout;
  /**
  The person the board is for, when it is one person's.
  */
  personId?: number;
  /**
  The widgets a parent may add here, by id. Left out, every widget there is.
  */
  palette?: readonly string[];
  /**
  True for a board that is itself behind the parent PIN. Only such a board
  is offered the widgets that are for the parents alone.
  */
  isParentsBoard?: boolean;
}

/**
Turns arranging on and off for the board on this screen. On an enrolled
wall it first asks for a parent's PIN. While arranging is on,
everything arranging needs beyond the tiles themselves is here in the
header, over the page and not in it, and no wider on a phone than the
button it replaces: the gallery of what can be added, the size of the grid, and whether the
arrangement was saved. Nothing on the board moves to make room.
*/
export function ArrangeButton({
  isArranging,
  onChange,
  layout,
  personId,
  palette,
  isParentsBoard = false,
}: ArrangeButtonProperties) {
  const registry = useRegistry();
  // An enrolled screen nobody has unlocked is the wall the children use. A
  // screen with no server, or one that was never enrolled, has nothing to
  // unlock: it arranges for itself, and the board says it was not saved.
  const parent = useAskParent('arrange this page');
  const { isLocked } = useScreenLock();
  const leave = useLeave();
  const [isPicking, setIsPicking] = useState(false);
  const [isSizing, setIsSizing] = useState(false);
  const isOffered = (widget: Widget) =>
    (!palette || palette.includes(widget.id)) &&
    (!widget.isPersonal || personId !== undefined) &&
    (!widget.isParentsOnly || isParentsBoard);
  return (
    <>
      {isArranging && layout.saveError !== undefined ? (
        <Badge tone="attention" size="lg" role="alert">
          Only on this screen
          <VisuallyHidden>{`. It could not be saved for the others: ${layout.saveError}`}</VisuallyHidden>
        </Badge>
      ) : null}
      {isArranging ? (
        <Button
          kind="quiet"
          aria-label="Add a tile"
          onClick={() => {
            setIsPicking(true);
          }}
        >
          <Icon of={IconPlus} />
          <Box component="span" visibleFrom="sm" ml="xs">
            Add a tile
          </Box>
        </Button>
      ) : null}
      {isArranging ? (
        <IconButton
          label={
            layout.grid
              ? `Size of the grid: ${layout.grid.across} across, ${layout.grid.down} down`
              : 'Size of the grid: none'
          }
          onClick={() => {
            setIsSizing(true);
          }}
          icon={IconGridDots}
        />
      ) : null}
      <GridPicker
        isOpen={isArranging && isSizing}
        onClose={() => {
          setIsSizing(false);
        }}
        {...(layout.grid && { grid: layout.grid })}
        onChange={layout.setGrid}
      />
      <TilePicker
        isOpen={isArranging && isPicking}
        onClose={() => {
          setIsPicking(false);
        }}
        layout={layout}
        modules={registry.modules}
        isOffered={isOffered}
        {...(personId === undefined ? {} : { personId })}
      />
      <Button
        kind={isArranging ? 'primary' : 'quiet'}
        aria-pressed={isArranging}
        aria-label={isArranging ? 'Done arranging' : 'Arrange'}
        leftSection={<Icon of={IconLayoutDashboard} />}
        onClick={() => {
          if (isArranging) {
            onChange(false);
            // On a locked screen the PIN was for arranging and nothing after it.
            if (isLocked) void leave();
          } else {
            parent.ask(() => {
              onChange(true);
            });
          }
        }}
      >
        {isArranging ? 'Done' : 'Arrange'}
        {isArranging ? (
          <Box component="span" visibleFrom="sm">
            &nbsp;arranging
          </Box>
        ) : null}
      </Button>
      {parent.gate}
    </>
  );
}
