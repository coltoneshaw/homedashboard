import { Box, VisuallyHidden } from '@mantine/core';
import { useState } from 'react';
import { IconClock, IconGridDots, IconLayoutDashboard, IconPlus } from '@tabler/icons-react';
import { Badge, Button, IconButton, Icon } from '@/shared/ds';
import type { BoardLayout } from './boardStore';
import { useRegistry } from './registry';
import { GridPicker } from './GridPicker';
import { scheduleWords } from './schedule';
import { ScheduleDialog } from './ScheduleDialog';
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
  The person the board is for, when it is one person's.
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
  personId,
  palette,
  isParentsBoard = false,
}: ArrangeButtonProperties) {
  const registry = useRegistry();
  const [isPicking, setIsPicking] = useState(false);
  const [isSizing, setIsSizing] = useState(false);
  const [isTiming, setIsTiming] = useState(false);
  if (!layout.canArrange) return null;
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
      {isArranging ? (
        <IconButton
          label={
            layout.schedule
              ? `When this view shows: ${scheduleWords(layout.schedule)}`
              : 'When this view shows: always'
          }
          onClick={() => {
            setIsTiming(true);
          }}
          icon={IconClock}
        />
      ) : null}
      {isArranging && isTiming ? (
        <ScheduleDialog
          subject="This whole view"
          kind="view"
          {...(layout.schedule && { schedule: layout.schedule })}
          tiles={layout.items.map((placement) => ({
            id: placement.id,
            name: registry.widget(placement.widget)?.name ?? placement.id,
            ...(placement.schedule && { schedule: placement.schedule }),
          }))}
          onSave={(next) => {
            layout.setSchedule(next);
            setIsTiming(false);
          }}
          onClose={() => {
            setIsTiming(false);
          }}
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
