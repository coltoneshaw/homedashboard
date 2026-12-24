import { Box, VisuallyHidden } from '@mantine/core';
import { useState } from 'react';
import {
  IconClock,
  IconGridDots,
  IconLayoutDashboard,
  IconPlus,
  IconRestore,
  IconTemplate,
} from '@tabler/icons-react';
import { Badge, Button, ConfirmDialog, IconButton, Icon } from '@/shared/ds';
import type { BoardLayout } from './boardStore';
import { subjectOf } from './frame';
import type { BoardSubject } from './frame';
import { useRegistry } from './registry';
import { GridPicker } from './GridPicker';
import { offeredOn } from './offers';
import { scheduleWords } from './schedule';
import { ScheduleDialog } from './ScheduleDialog';
import { TileNames } from './TileNames';
import { TilePicker } from './TilePicker';
import type { Placement } from './widget';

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
  /**
  Tiles the page thinks belong on this board: the gallery's first group.
  */
  suggests?: readonly Placement[];
  /**
  The board this one starts from. While arranging, it adds "Use this
  layout for every {label}", which saves this board's tiles, less what
  `strip` takes out, as the template's, and "Back to the starting layout",
  which forgets this board's own arrangement. The first is there only for
  someone the server says may arrange the template too.
  */
  template?: BoardTemplate;
}

/**
The board a board starts from, as arranging offers it.
*/
export interface BoardTemplate {
  /**
  The template board's key.
  */
  key: string;
  /**
  What every board that starts from it is, in a few words: "Use this layout for every {label}".
  */
  label: string;
  /**
  Takes out of this board's tiles every one that names this board's own
  thing, so the template carries none of it.
  */
  strip: (items: readonly Placement[]) => readonly Placement[];
}

/**
Turns arranging on and off for the board on this screen. It is there only
for someone the server says may arrange this board (`layout.canArrange`): a
parent, or the person whose page it is. For anyone else, and on the wall
with nobody signed in, there is nothing here at all. While arranging is on,
everything arranging needs beyond the tiles themselves is here in the
header, over the page and not in it, and no wider on a phone than the
button it replaces: the gallery of what can be added, the size of the grid, whether the
arrangement was saved, and for a board that starts from another the way to share its layout or go
back to the start. Nothing on the board moves to make room.
*/
export function ArrangeButton({
  isArranging,
  onChange,
  layout,
  subject,
  personId,
  palette,
  isParentsBoard = false,
  suggests,
  template,
}: ArrangeButtonProperties) {
  const registry = useRegistry();
  const [isPicking, setIsPicking] = useState(false);
  const [isSizing, setIsSizing] = useState(false);
  const [asking, setAsking] = useState<'share' | 'reset'>();
  const [isTiming, setIsTiming] = useState(false);
  // The gallery is never offered empty: not until the server has said which widgets are this reader's.
  if (!layout.canArrange || !registry.isWidgetsKnown) return null;
  const about = subjectOf(subject, personId);
  const isOffered = offeredOn({
    ...(palette && { palette }),
    subject: about,
    isParentsBoard,
  });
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
      {isArranging && template && layout.canArrangeTemplate ? (
        <IconButton
          label={`Use this layout for every ${template.label}`}
          onClick={() => {
            setAsking('share');
          }}
          icon={IconTemplate}
        />
      ) : null}
      {isArranging && template ? (
        <IconButton
          label="Back to the starting layout"
          onClick={() => {
            setAsking('reset');
          }}
          icon={IconRestore}
        />
      ) : null}
      {template ? (
        <ConfirmDialog
          opened={isArranging && asking === 'share'}
          onClose={() => {
            setAsking(undefined);
          }}
          title={`Use this layout for every ${template.label}?`}
          confirmLabel="Use this layout"
          kind="primary"
          onConfirm={() => {
            layout.saveAs(template.key, template.strip(layout.items));
          }}
        >
          {`Every ${template.label} that has not been arranged on its own starts like this one.`}
        </ConfirmDialog>
      ) : null}
      {template ? (
        <ConfirmDialog
          opened={isArranging && asking === 'reset'}
          onClose={() => {
            setAsking(undefined);
          }}
          title="Back to the starting layout?"
          confirmLabel="Start again"
          onConfirm={() => {
            layout.reset();
          }}
        >
          How this board was arranged is forgotten, and it shows the layout it started with.
        </ConfirmDialog>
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
        <TileNames items={layout.items} widgets={registry.widget}>
          {(tiles) => (
            <ScheduleDialog
              subject="This whole view"
              kind="view"
              {...(layout.schedule && { schedule: layout.schedule })}
              tiles={tiles}
              onSave={(next) => {
                layout.setSchedule(next);
                setIsTiming(false);
              }}
              onClose={() => {
                setIsTiming(false);
              }}
            />
          )}
        </TileNames>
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
        {...(suggests && { suggests })}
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
