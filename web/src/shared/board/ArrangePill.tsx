import { Box, Menu, Portal, VisuallyHidden } from '@mantine/core';
import {
  IconAlertTriangle,
  IconCheck,
  IconClock,
  IconDots,
  IconGridDots,
  IconPlus,
  IconRestore,
  IconTemplate,
} from '@tabler/icons-react';
import { useEffect, useRef, useState } from 'react';
import { Button, ConfirmDialog, Icon, Text, holdArranging, pick } from '@/shared/ds';
import classes from './ArrangePill.module.css';
import { isInOtherLayer } from './arrangeKeys';
import type { BoardLayout } from './boardStore';
import { subjectOf } from './frame';
import type { BoardSubject } from './frame';
import { GridPicker } from './GridPicker';
import { offeredOn } from './offers';
import { useRegistry } from './registry';
import { ScheduleDialog } from './ScheduleDialog';
import { TileNames } from './TileNames';
import { TilePicker } from './TilePicker';
import type { Placement } from './widget';

/**
What arranging a board offers beyond its tiles: what can be added and how
the board relates to the one it starts from.
*/
export interface ArrangeOptions {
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
Where the pill is drawn and how far above the bottom it sits: in the sheet
the board is in, or on the screen just above the dock. Read once it is on
the page, and again whenever the window or the dock changes size.
*/
function usePlace() {
  const anchor = useRef<HTMLSpanElement>(null);
  const [target, setTarget] = useState<HTMLElement>();
  const [bottom, setBottom] = useState(0);
  useEffect(() => {
    const sheet = anchor.current?.closest<HTMLElement>('[aria-modal="true"]');
    setTarget(sheet ?? document.body);
    const dock = sheet ? null : document.querySelector('[data-dock]');
    if (!dock) return;
    const measure = () => {
      setBottom(Math.max(0, window.innerHeight - dock.getBoundingClientRect().top));
    };
    measure();
    // The dock moves when it or the window changes size.
    const watch = new ResizeObserver(measure);
    watch.observe(dock);
    watch.observe(document.documentElement);
    return () => {
      watch.disconnect();
    };
  }, []);
  return { anchor, target, bottom };
}

/**
Everything arranging needs beyond the tiles, in one small pill in the
bottom right corner, above the dock where a hand reaches it: Add a tile,
More and Done, the one filled button. On a phone Add and More are icons,
named for a screen reader. More holds the rare things: whether the
arrangement was saved for every screen or is only on this one, the size of
the grid, the schedule (a dialog, opened only from here), and for a board that starts
from another the way to share its layout or go back to the start. Escape
with no tile picked is Done.
*/
export function ArrangePill({
  layout,
  onDone,
  subject,
  personId,
  palette,
  isParentsBoard = false,
  suggests,
  template,
}: ArrangeOptions & { onDone: () => void }) {
  const registry = useRegistry();
  const { anchor, target, bottom } = usePlace();
  const [isPicking, setIsPicking] = useState(false);
  const [isSizing, setIsSizing] = useState(false);
  const [isTiming, setIsTiming] = useState(false);
  const [asking, setAsking] = useState<'share' | 'reset'>();
  const about = subjectOf(subject, personId);
  const isOffered = offeredOn({
    ...(palette && { palette }),
    subject: about,
    isParentsBoard,
  });
  const isUnsaved = layout.saveError !== undefined;

  // Escape with nothing picked and nothing open over the board ends arranging.
  const done = useRef(onDone);
  useEffect(() => {
    done.current = onDone;
  });
  useEffect(() => {
    const onKey = (event: KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented || isInOtherLayer(event.target)) return;
      const layers = document.querySelectorAll('[role="dialog"]');
      if ([...layers].some((layer) => layer.querySelector('[data-placement]') === null)) return;
      done.current();
    };
    document.addEventListener('keydown', onKey);
    return () => {
      document.removeEventListener('keydown', onKey);
    };
  }, []);

  // The screen around the board knows it is being arranged: the dock goes quiet.
  useEffect(() => holdArranging(), []);

  // The Arrange button pressed has gone: the keys start on the first tile.
  useEffect(() => {
    if (document.activeElement && document.activeElement !== document.body) return;
    document.querySelector<HTMLElement>('[data-pick]')?.focus();
  }, []);

  return (
    <>
      <span ref={anchor} hidden />
      {isUnsaved ? (
        <VisuallyHidden role="alert">
          {`Only on this screen. It could not be saved for the others: ${layout.saveError}`}
        </VisuallyHidden>
      ) : null}
      {target ? (
        <Portal target={target}>
          <Box
            className={pick(classes, 'pill')}
            role="toolbar"
            aria-label="Arranging"
            data-arrange-keep
            style={{ bottom: `calc(${bottom}px + var(--mantine-spacing-sm))` }}
          >
            <Button
              kind="bare"
              aria-label="Add a tile"
              leftSection={<Icon of={IconPlus} size="sm" />}
              onClick={() => {
                setIsPicking(true);
              }}
            >
              <Box component="span" visibleFrom="sm">
                Add a tile
              </Box>
            </Button>
            <Menu position="top-end" offset={8} classNames={{ dropdown: pick(classes, 'menu') }}>
              <Menu.Target>
                <Button
                  kind="bare"
                  aria-label={isUnsaved ? 'More: only on this screen' : 'More'}
                  leftSection={
                    <Icon
                      of={isUnsaved ? IconAlertTriangle : IconDots}
                      size="sm"
                      {...(isUnsaved && { tone: 'attention' })}
                    />
                  }
                >
                  <Box component="span" visibleFrom="sm">
                    More
                  </Box>
                </Button>
              </Menu.Target>
              <Menu.Dropdown data-arrange-keep>
                <Menu.Label>
                  {isUnsaved ? (
                    <Text size="xs" tone="attention">
                      <Icon of={IconAlertTriangle} size="xs" tone="attention" /> Only on this screen
                    </Text>
                  ) : (
                    <Text size="xs" tone="quiet">
                      <Icon of={IconCheck} size="xs" tone="quiet" /> Saved for every screen
                    </Text>
                  )}
                </Menu.Label>
                <Menu.Item
                  className={pick(classes, 'item')}
                  aria-label={
                    layout.grid
                      ? `Grid size: ${layout.grid.across} across, ${layout.grid.down} down`
                      : 'Grid size: none'
                  }
                  leftSection={<Icon of={IconGridDots} size="sm" tone="quiet" />}
                  {...(layout.grid && {
                    rightSection: (
                      <Text size="xs" tone="quiet">
                        {`${layout.grid.across} × ${layout.grid.down}`}
                      </Text>
                    ),
                  })}
                  onClick={() => {
                    setIsSizing(true);
                  }}
                >
                  Grid size
                </Menu.Item>
                <Menu.Item
                  className={pick(classes, 'item')}
                  leftSection={<Icon of={IconClock} size="sm" tone="quiet" />}
                  onClick={() => {
                    setIsTiming(true);
                  }}
                >
                  Schedule
                </Menu.Item>
                {template && layout.canArrangeTemplate ? (
                  <Menu.Item
                    className={pick(classes, 'item')}
                    leftSection={<Icon of={IconTemplate} size="sm" tone="quiet" />}
                    onClick={() => {
                      setAsking('share');
                    }}
                  >
                    {`Use this layout for every ${template.label}`}
                  </Menu.Item>
                ) : null}
                {template ? (
                  <Menu.Item
                    className={pick(classes, 'item')}
                    leftSection={<Icon of={IconRestore} size="sm" tone="quiet" />}
                    onClick={() => {
                      setAsking('reset');
                    }}
                  >
                    Back to the starting layout
                  </Menu.Item>
                ) : null}
              </Menu.Dropdown>
            </Menu>
            <Button kind="primary" leftSection={<Icon of={IconCheck} size="sm" />} onClick={onDone}>
              Done
            </Button>
          </Box>
        </Portal>
      ) : null}
      {template ? (
        <ConfirmDialog
          opened={asking === 'share'}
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
          opened={asking === 'reset'}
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
      {isTiming ? (
        <TileNames items={layout.items} widgets={registry.widget}>
          {(tiles) => (
            <ScheduleDialog
              subject="This whole view"
              kind="view"
              {...(layout.schedule && { schedule: layout.schedule })}
              tiles={tiles}
              onSave={({ schedule: next }) => {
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
        isOpen={isSizing}
        onClose={() => {
          setIsSizing(false);
        }}
        {...(layout.grid && { grid: layout.grid })}
        onChange={layout.setGrid}
      />
      <TilePicker
        isOpen={isPicking}
        onClose={() => {
          setIsPicking(false);
        }}
        layout={layout}
        modules={registry.modules}
        isOffered={isOffered}
        {...(about && { subject: about })}
        {...(suggests && { suggests })}
      />
    </>
  );
}
