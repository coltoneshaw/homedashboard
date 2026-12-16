import { Box, VisuallyHidden } from '@mantine/core';
import { useState } from 'react';
import { IconGridDots, IconLayoutDashboard, IconPlus } from '@tabler/icons-react';
import { Badge, Button, IconButton, Icon } from '@/shared/ds';
import type { BoardLayout } from './boardStore';
import { subjectOf } from './frame';
import type { BoardSubject } from './frame';
import { useRegistry } from './registry';
import { GridPicker } from './GridPicker';
import { TilePicker } from './TilePicker';
import type { Widget } from './widget';

interface ArrangeButtonProperties {
  isArranging: boolean;
  onChange: (isArranging: boolean) => void;
  /**
  The board being arranged, so tiles can be added to it from here.
  */
  layout: BoardLayout;
  /**
  The one thing the board is for. A widget for one kind of thing is
  offered only when the subject is of that kind.
  */
  subject?: BoardSubject;
  /**
  The person the board is for: short for a subject of kind 'person'.
  */
  personId?: number;
  /**
  The widgets a parent may add here, by id. Left out, every widget there is.
  */
  palette?: readonly string[];
  /**
  True for a board that is the parents' own. Only such a board is offered
  the widgets that are for the parents alone.
  */
  isParentsBoard?: boolean;
}

/**
Turns arranging on and off for the board on this screen. It is there only
for someone the server says may arrange this board (`layout.canArrange`): a
parent, or the person whose page it is. For anyone else, and on the wall
with nobody signed in, there is nothing here at all. While arranging is on,
everything arranging needs beyond the tiles themselves is here in the
header, over the page and not in it, and no wider on a phone than the
button it replaces: the gallery of what can be added, the size of the grid, and whether the
arrangement was saved. Nothing on the board moves to make room.
*/
export function ArrangeButton({
  isArranging,
  onChange,
  layout,
  subject,
  personId,
  palette,
  isParentsBoard = false,
}: ArrangeButtonProperties) {
  const registry = useRegistry();
  const [isPicking, setIsPicking] = useState(false);
  const [isSizing, setIsSizing] = useState(false);
  if (!layout.canArrange) return null;
  const about = subjectOf(subject, personId);
  const isOffered = (widget: Widget) =>
    (!palette || palette.includes(widget.id)) &&
    (widget.subject === undefined || widget.subject === about?.kind) &&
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
        {...(about && { subject: about })}
      />
      <Button
        kind={isArranging ? 'primary' : 'quiet'}
        aria-pressed={isArranging}
        aria-label={isArranging ? 'Done arranging' : 'Arrange'}
        leftSection={<Icon of={IconLayoutDashboard} />}
        onClick={() => {
          onChange(!isArranging);
        }}
      >
        {isArranging ? 'Done' : 'Arrange'}
        {isArranging ? (
          <Box component="span" visibleFrom="sm">
            &nbsp;arranging
          </Box>
        ) : null}
      </Button>
    </>
  );
}
