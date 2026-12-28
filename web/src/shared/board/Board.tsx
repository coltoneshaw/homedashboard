import { UnstyledButton, VisuallyHidden } from '@mantine/core';
import { use, useEffect, useId, useRef, useState } from 'react';
import type { ComponentProps, KeyboardEvent } from 'react';
import { useNavigate } from 'react-router';
import type { Day } from '@/lib/dates';
import { qk } from '@/lib/queryKeys';
import {
  Button,
  ConfirmDialog,
  FittedSizeContext,
  Notice,
  Tile,
  TileGrid,
  pick,
  tileSpan,
} from '@/shared/ds';
import type { Offer, TileFrame } from '@/shared/ds';
import { TileControls } from './ArrangeControls';
import { BoardPages } from './BoardPages';
import { sizeWords, stepSize } from './sizeSteps';
import type { Picking } from './ArrangeControls';
import classes from './ArrangeControls.module.css';
import { isInOtherLayer } from './arrangeKeys';
import type { BoardLayout } from './boardStore';
import { FrameContext, framedSubject, subjectOf } from './frame';
import { offeredOn } from './offers';
import { useAskAgain } from './useAskAgain';
import { useNotices } from './useNotices';
import type { BoardSubject, Frame, TileBox } from './frame';
import { fitOffers } from './fitOffers';
import { useRegistry } from './registry';
import { hiddenNow, isOn, nextOnWords, scheduleWords, shownAt, shownWords } from './schedule';
import { AwayPicked, NotShowing } from './NotShowing';
import { useAwaySlot } from './arrangeSlot';
import { PlacedTile } from './PlacedTile';
import { ScheduleDialog } from './ScheduleDialog';
import { TileNames } from './TileNames';
import { TileEditor } from './TileEditor';
import { TilePicker } from './TilePicker';
import { TilePreview } from './TilePreview';
import { useSession } from './useSession';
import { useHeldWhileTouched } from './useHeld';
import { useNow } from './useNow';
import { useTileDrag } from './useTileDrag';
import type { Placement, Widget } from './widget';

interface BoardProperties {
  /**
  The board's tiles and what arranging can do to them: a `useBoardLayout`.
  */
  layout: BoardLayout;
  /**
  The board fits its window (`TileGrid`'s `fits`). Left out, the page scrolls.
  */
  fits?: boolean;
  /**
  A parent is arranging: a tap picks a tile and shows its controls in its
  corners, and tiles can be dragged. Nothing on the board moves to make room.
  */
  isArranging?: boolean;
  /**
  The one thing the board is for, passed to every widget on it.
  */
  subject?: BoardSubject;
  /**
  The person the board is for: short for a subject of kind 'person'.
  */
  personId?: number;
  /**
  fit: the rows share the height of the screen, for a board that never
  scrolls. unit: every row is one unit tall and the board scrolls.
  A board on a grid of squares (`layout.grid`) is laid out by that instead.
  */
  rows?: 'fit' | 'unit';
  /**
  The most cells across. The board fits as many as its own width holds,
  up to this many: six is the wall.
  */
  most?: ComponentProps<typeof TileGrid>['most'];
  /**
  Tiles the page thinks belong on this board, with their settings: the
  first group of the gallery Add a tile opens.
  */
  suggests?: readonly Placement[];
  /**
  The page's say that nobody arranges this board (a thing put away): no
  gallery, whatever the server answers.
  */
  isFixed?: boolean;
  /**
  The widgets that may be added here, by id, as the Arrange button is given them.
  */
  palette?: readonly string[];
  /**
  True for a board that is the parents' own: the square offers the tiles
  for the parents alone, as the Arrange button does.
  */
  isParentsBoard?: boolean;
}

type Drag = NonNullable<TileFrame['arranging']>['drag'];

/**
The keys that move the picked tile one place earlier or later, and those
that make it one size smaller or bigger.
*/
const MOVES = new Map<string, -1 | 1>([
  ['ArrowLeft', -1],
  ['ArrowUp', -1],
  ['ArrowRight', 1],
  ['ArrowDown', 1],
]);
const STEPS = new Map<string, -1 | 1>([
  ['+', 1],
  ['=', 1],
  ['-', -1],
  ['_', -1],
]);

/**
Where a tile is, for a screen reader: "place 2 of 5".
*/
function placeWords(at: number, count: number): string {
  return `place ${at + 1} of ${count}`;
}

/**
One tile's place on the board. A tile whose choice has gone (the goal was
removed) is left off. The first Tile the widget draws takes the place's
shape and, while arranging, its controls.
*/
function Slot({
  widget,
  frame,
  drag,
  picking,
  today,
  minutes,
}: {
  widget: Widget;
  frame: Frame;
  drag: Drag;
  picking: Picking;
  today: Day;
  minutes: number;
}) {
  const choices = widget.useChoices();
  const notices = useNotices();
  // A fitted board may draw the tile at a smaller size it offers (TileGrid).
  const size = use(FittedSizeContext) ?? frame.placement.size;
  const placement = size === frame.placement.size ? frame.placement : { ...frame.placement, size };
  // A tile that can be repeated is named by the board, not by what it shows.
  const isChoosing = widget.isDrawnWhileChoosing && choices.length === 0;
  if (
    !isChoosing &&
    !widget.isRepeatable &&
    choices.every((choice) => choice.id !== frame.placement.id)
  )
    return null;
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
  const { schedule, shown } = frame.placement;
  const shownSaid = shownWords(shown);
  const place: TileFrame = {
    size,
    id: placement.id,
    // While arranging, a tile with times says them; one that is off stays on the page, faded.
    ...(frame.isArranging &&
      schedule && {
        when: { words: scheduleWords(schedule), isOff: !isOn(schedule, today, minutes) },
      }),
    // And one the server hid or kept has a small icon that opens when it shows.
    ...(frame.isArranging &&
      shownSaid && {
        shown: {
          words: shownSaid,
          isHidden: shown?.state === 'hidden',
          onOpen: () => {
            frame.onTimes();
          },
        },
      }),
    ...(noticed > 0 && { noticed }),
    ...(frame.isArranging && {
      arranging: {
        drag,
        controls: (name) => <TileControls frame={frame} name={name} picking={picking} />,
      },
    }),
  };
  return (
    <FrameContext value={frame}>
      <PlacedTile isArranging={frame.isArranging} place={place} name={widget.name}>
        {widget.render(placement)}
      </PlacedTile>
    </FrameContext>
  );
}

/**
The grid's offers, when there are any.
*/
function withOffers(offers: Offer[] | undefined): { offers?: Offer[] } {
  return offers ? { offers } : {};
}

/**
The way out of a held board's tile once it has waited long.
*/
function TryHeldAgain({ onClick }: { onClick: () => void }) {
  return (
    <Button kind="quiet" onClick={onClick}>
      Try again
    </Button>
  );
}

/**
What a page says when every tile on it is waiting for a connection. A parent
is told what to connect and is offered Admin; anyone else, and a locked wall,
is only told a parent can.
*/
function NothingConnected({ names }: { names: readonly string[] }) {
  const session = useSession();
  const navigate = useNavigate();
  const isParent = session.data?.authenticated === true && session.data.canAdmin;
  if (!isParent)
    return (
      <Notice
        kind="not-connected"
        title="Nothing to show here yet"
        detail="A parent can connect what this page needs in Admin."
      />
    );
  return (
    <Notice
      kind="not-connected"
      title="Nothing to show here yet"
      detail={
        names.length > 0
          ? `Connect ${[...new Set(names)].join(' or ')} in Admin, under Integrations, and this page fills in.`
          : 'What this page needs cannot be connected yet.'
      }
      action={
        <Button
          onClick={() => {
            void navigate('/admin/integrations');
          }}
        >
          Open Connections
        </Button>
      }
    />
  );
}

/**
A dashboard: the tiles of a layout on one even grid. Each tile is drawn by
the widget it names, in the shape the layout gives it. The board knows
nothing about what is inside a tile, and a widget knows nothing about the
board beyond the shape it was given.

Tiles are added from Add a tile in the arrange bar, which opens the
gallery: not on a fixed board, one that follows its data, a kid-locked
screen, or a grid with no free cell. Nothing is drawn after the last tile,
so opening Arrange moves no tile.
*/
export function Board({
  layout,
  fits = false,
  isArranging = false,
  subject,
  personId,
  rows = 'unit',
  most = 4,
  suggests,
  isFixed = false,
  palette,
  isParentsBoard = false,
}: BoardProperties) {
  const registry = useRegistry();
  const { items } = layout;
  const [pickedId, setPickedId] = useState<string>();
  // A tile not showing now, picked from the bar's list of them.
  const [awayId, setAwayId] = useState<string>();
  // What was last done, said to a screen reader.
  const [said, setSaid] = useState('');
  // The tile whose press takes the focus back once the board has moved it.
  const focusOn = useRef<string>(undefined);
  const showAdded = useRef<string>(undefined);
  const hintId = useId();
  // Only while arranging, and only a tile that is still there, is picked.
  const picked = isArranging ? items.find((placement) => placement.id === pickedId) : undefined;
  const { dragOf, wasDragged } = useTileDrag(layout, {
    pickedId: picked?.id,
    onDrop: (id) => {
      setPickedId(id);
      focusOn.current = id;
    },
  });
  const now = useNow();
  const awaySlot = useAwaySlot();
  // What is on right now. Arranging under a docked bar lays out the same, so
  // nothing moves when Arrange opens, and the bar lists what is not showing.
  // Elsewhere arranging keeps every tile, so an off one cannot get lost.
  // While someone touches the screen the board stays at the moment they started,
  // so a tile coming or going never moves another under a finger. The same holds
  // for a tile the server hides or shows again.
  const offNow = hiddenNow(items);
  const at = useHeldWhileTouched(
    { today: now.today, minutes: now.minutes, hidden: new Set(offNow) },
    `${now.today} ${now.minutes} ${offNow.join(' ')}`,
  );
  const isAwayListed = isArranging && awaySlot !== null;
  const shown = shownAt(items, at, isArranging && !isAwayListed);
  const away = isAwayListed
    ? items.filter((placement) => !shown.includes(placement) && registry.widget(placement.widget))
    : [];
  const awayPicked = picked ? undefined : away.find((placement) => placement.id === awayId);
  const [editing, setEditing] = useState<{
    id: string;
    box?: TileBox;
    isOnlyTimes?: boolean;
  }>();
  // A tile a parent fills in, picked from the gallery: it goes on the page only when saved.
  const [draft, setDraft] = useState<Placement>();
  const [removing, setRemoving] = useState<{ id: string; name: string }>();
  const about = subjectOf(subject, personId);
  const framed = framedSubject(about);
  // The cells the tiles the board draws take; a grid with none left takes no more.
  let taken = 0;
  for (const placement of items) {
    const { cols, rows: down } = tileSpan(placement.size);
    if (registry.widget(placement.widget)) taken += cols * down;
  }
  const hasRoom = !layout.grid || taken < layout.grid.across * layout.grid.down;
  // Until the server has said which widgets this reader may see, and has
  // answered for this board, no tile is mounted and nothing is added.
  const isHeld = !registry.isWidgetsKnown || !layout.isAnswered;
  // What a held board waits for: who is here, the widget list and its own answer. After a long
  // wait its tiles say so and ask for all three again.
  const askAgain = useAskAgain();
  const retryHeld = () => {
    askAgain([qk.session.all(), qk.modules.all()]);
    layout.retry();
  };
  const canAdd = !isHeld && layout.canArrange && !isFixed && !layout.isFollowing && hasRoom;

  // Escape puts the picked tile down, and a tap on bare background does too.
  // Escape with nothing picked is the arrange pill's: it leaves arranging.
  const isAnyPicked = picked !== undefined || awayPicked !== undefined;
  useEffect(() => {
    if (!isAnyPicked) return;
    const putDown = () => {
      setPickedId(undefined);
      setAwayId(undefined);
    };
    const onKey = (event: globalThis.KeyboardEvent) => {
      if (event.key !== 'Escape' || event.defaultPrevented || isInOtherLayer(event.target)) return;
      event.preventDefault();
      putDown();
      setSaid('Put down');
    };
    const onTap = (event: MouseEvent) => {
      // The tap a browser sends on letting go of a drag is not a tap on the background.
      if (wasDragged()) return;
      const { target } = event;
      const isBare =
        target instanceof Element &&
        target.isConnected &&
        !target.closest('[data-placement], [data-arrange-keep]') &&
        !isInOtherLayer(target);
      if (isBare) putDown();
    };
    // Caught on the way down, so the pill's Escape (leave arranging) never sees it.
    document.addEventListener('keydown', onKey, { capture: true });
    document.addEventListener('click', onTap);
    return () => {
      document.removeEventListener('keydown', onKey, { capture: true });
      document.removeEventListener('click', onTap);
    };
  }, [isAnyPicked, wasDragged]);

  // A tile just added from the gallery is brought into view, wherever it went.
  useEffect(() => {
    const id = showAdded.current;
    if (id === undefined) return;
    const tile = document.querySelector<HTMLElement>(`[data-tile-id="${CSS.escape(id)}"]`);
    if (!tile) return;
    showAdded.current = undefined;
    tile.scrollIntoView({ block: 'nearest', behavior: 'smooth' });
  });

  // A tile the keys moved keeps the focus on its press, wherever it went.
  useEffect(() => {
    const id = focusOn.current;
    if (id === undefined) return;
    focusOn.current = undefined;
    document
      .querySelector<HTMLElement>(`[data-placement="${CSS.escape(id)}"] [data-pick]`)
      ?.focus();
  });

  const pickingOf = (placement: Placement, frame: Frame): Picking => ({
    isPicked: picked?.id === placement.id,
    hintId,
    onPick: (name) => {
      if (wasDragged()) return;
      if (picked?.id === placement.id) {
        setPickedId(undefined);
        setSaid(`${name} put down`);
        return;
      }
      setPickedId(placement.id);
      setAwayId(undefined);
      const at = items.indexOf(placement);
      setSaid(`${name} picked, ${placeWords(at, items.length)}, ${sizeWords(placement.size)}`);
    },
    onKey: (event: KeyboardEvent<HTMLButtonElement>, name) => {
      if (picked?.id !== placement.id) return;
      const way = MOVES.get(event.key);
      const step = STEPS.get(event.key);
      const at = items.indexOf(placement);
      if (way !== undefined) {
        event.preventDefault();
        const move = way < 0 ? frame.onBack : frame.onForward;
        if (!move) {
          setSaid(`${name} is already ${placeWords(at, items.length)}`);
          return;
        }
        move();
        focusOn.current = placement.id;
        setSaid(`${name} moved to ${placeWords(at + way, items.length)}`);
        return;
      }
      if (step === undefined) return;
      event.preventDefault();
      const next = stepSize(frame.sizes, placement.size, step);
      if (!next) {
        setSaid(`${name} is ${sizeWords(placement.size)}, as far as it goes`);
        return;
      }
      frame.onResize(next);
      setSaid(`${name} is ${sizeWords(next)}`);
    },
  });
  const frameOf = (placement: Placement, index: number, widget: Widget): Frame => {
    const before = items[index - 1];
    const after = items[index + 1];
    const openTimes = (from?: TileBox) => {
      setEditing({ id: placement.id, isOnlyTimes: true, ...(from && { box: from }) });
    };
    return {
      placement,
      sizes: widget.sizes,
      ...framed,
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
      onTimes: openTimes,
      ...(widget.renderSettings
        ? {
            onEdit: (from?: TileBox) => {
              setEditing({ id: placement.id, ...(from && { box: from }) });
            },
          }
        : {
            onSchedule: openTimes,
          }),
      ...(!layout.isFollowing &&
        !layout.isKept(placement.id) && {
          onRemove: (name: string) => {
            setRemoving({ id: placement.id, name });
          },
        }),
    };
  };

  const editedAt = items.findIndex((placement) => placement.id === editing?.id);
  const edited = items[editedAt];
  const editedWidget = edited && registry.widget(edited.widget);
  const draftWidget = draft && registry.widget(draft.widget);

  const hidden = items.flatMap((placement) => registry.waiting.get(placement.widget) ?? []);
  const isAllWaiting = items.length > 0 && items.every((each) => registry.waiting.has(each.widget));
  // With a tile picked, the free place at the end of the board is a slot a tap moves it to.
  const isLast = picked !== undefined && items.at(-1)?.id === picked.id;
  // Only in a cell that is already free, so picking a tile never adds a row
  // (the grid draws a spare only then). Dragging onto the last tile, or the
  // arrow keys, move it to the end without one.
  const endSlot =
    picked && !isLast ? (
      <UnstyledButton
        className={pick(classes, 'slot')}
        aria-label="Move here"
        data-arrange-keep
        // A spare is one free cell; on a fixed grid it takes the tile's shape.
        {...(layout.grid && {
          __vars: {
            '--tile-cols': String(tileSpan(picked.size).cols),
            '--tile-rows': String(tileSpan(picked.size).rows),
          },
        })}
        onClick={() => {
          layout.moveBefore(picked.id, undefined);
          focusOn.current = picked.id;
          setSaid(`Moved to place ${items.length} of ${items.length}`);
        }}
      />
    ) : undefined;

  return (
    <>
      {isAllWaiting ? <NothingConnected names={hidden} /> : null}
      {isArranging ? (
        <VisuallyHidden id={hintId}>
          Arrow keys move it, plus and minus change its size, Escape puts it down.
        </VisuallyHidden>
      ) : null}
      {/* Also outside arranging: what the gallery put on is said too. */}
      {isArranging || said !== '' ? (
        <VisuallyHidden role="status" aria-live="polite">
          {said}
        </VisuallyHidden>
      ) : null}
      <TileGrid
        fits={fits}
        isArranging={isArranging}
        pager={(room, count) => <BoardPages room={room} count={count} />}
        {...(layout.grid
          ? { squares: layout.grid, columns: { base: 1, sm: 2 } }
          : {
              most,
              rows: rows === 'fit' ? 'fit' : 'fixed',
              ...(endSlot && { spare: endSlot }),
              sizes: shown
                .filter((placement) => isHeld || registry.widget(placement.widget))
                .map((placement) => placement.size),
              // Only the board's own defaults are fitted to the page (fitOffers).
              ...withOffers(
                fitOffers({
                  shown,
                  widget: registry.widget,
                  isArranged: layout.isArranged,
                  isHeld,
                }),
              ),
            })}
      >
        {shown.map((placement) => {
          // A quiet tile in its place until the server says which widgets this
          // reader may see and what this board is: nothing is mounted, so
          // nothing is asked for.
          if (isHeld) {
            return (
              <Tile key={placement.id} size={placement.size}>
                <Notice
                  kind="waiting"
                  title="Loading"
                  // One way out for the board, on its first tile.
                  {...(placement === shown[0] && { action: <TryHeldAgain onClick={retryHeld} /> })}
                />
              </Tile>
            );
          }
          const index = items.indexOf(placement);
          const widget = registry.widget(placement.widget);
          if (!widget) return null;
          const frame = frameOf(placement, index, widget);
          const drag = dragOf(placement.id);
          // A tile from a module that is switched off is skipped, and kept in the layout.
          return (
            <Slot
              key={placement.id}
              widget={widget}
              frame={frame}
              drag={{
                ...drag,
                ...(picked?.id === placement.id && { 'data-picked': true }),
                ...(picked && picked.id !== placement.id && { 'data-resting': true }),
              }}
              picking={pickingOf(placement, frame)}
              today={now.today}
              minutes={now.minutes}
            />
          );
        })}
        {hasRoom && layout.grid ? endSlot : null}
      </TileGrid>
      {canAdd || (!isHeld && layout.isPicking) ? (
        <TilePicker
          isOpen={layout.isPicking}
          onClose={() => {
            layout.setPicking(false);
          }}
          layout={layout}
          modules={registry.modules}
          isOffered={offeredOn({ ...(palette && { palette }), subject: about, isParentsBoard })}
          {...(about && { subject: about })}
          {...(suggests && { suggests })}
          fillIn={(placement) => {
            const widget = registry.widget(placement.widget);
            const isFilledIn = Boolean(widget?.renderSettings) && widget?.isRepeatable === true;
            if (!isFilledIn || placement.settings !== undefined) return false;
            setDraft(placement);
            return true;
          }}
          onAdded={(placement) => {
            showAdded.current = placement.id;
            setSaid('Added to this page');
          }}
        />
      ) : null}
      <ConfirmDialog
        opened={isArranging && removing !== undefined}
        title={`Take ${removing?.name ?? 'this tile'} off this page?`}
        confirmLabel="Take it off"
        kind="danger"
        onClose={() => {
          setRemoving(undefined);
        }}
        onConfirm={() => {
          if (removing) layout.remove(removing.id);
          setRemoving(undefined);
          setPickedId(undefined);
          setAwayId(undefined);
          setSaid('Taken off this page');
        }}
      >
        Its settings go with it.
      </ConfirmDialog>
      {away.length > 0 ? (
        <TileNames items={away} widgets={registry.widget}>
          {(tiles) => {
            const awayTiles = away.map((placement, index) => {
              const { schedule } = placement;
              const words =
                shownWords(placement.shown) ?? (schedule ? scheduleWords(schedule) : 'Not showing');
              const next = schedule && nextOnWords(schedule, now.today, now.minutes);
              return {
                id: placement.id,
                name: tiles[index]?.name ?? placement.widget,
                words,
                ...(next && { next }),
              };
            });
            const pickedTile = awayTiles.find((tile) => tile.id === awayPicked?.id);
            return (
              <>
                <NotShowing
                  tiles={awayTiles}
                  isHidden={isAnyPicked}
                  onPick={(id) => {
                    setPickedId(undefined);
                    setAwayId(id);
                    const name = awayTiles.find((tile) => tile.id === id)?.name ?? 'Tile';
                    setSaid(`${name} picked, not showing now`);
                  }}
                />
                {pickedTile ? (
                  <AwayPicked
                    tile={pickedTile}
                    onWhen={() => {
                      setEditing({ id: pickedTile.id, isOnlyTimes: true });
                    }}
                    {...(!layout.isFollowing &&
                      !layout.isKept(pickedTile.id) && {
                        onRemove: () => {
                          setRemoving({ id: pickedTile.id, name: pickedTile.name });
                        },
                      })}
                  />
                ) : null}
              </>
            );
          }}
        </TileNames>
      ) : null}
      {draft && draftWidget ? (
        <TileNames items={items} widgets={registry.widget}>
          {(tiles) => (
            <TileEditor
              widget={draftWidget}
              frame={frameOf(draft, items.length, draftWidget)}
              tiles={tiles}
              onSave={(settings) => {
                layout.add({ ...draft, settings });
                showAdded.current = draft.id;
                setSaid('Added to this page');
              }}
              onSchedule={({ schedule, showWhen }) => {
                const { schedule: _gone, showWhen: _off, ...rest } = draft;
                setDraft({ ...rest, ...(schedule && { schedule }), ...(showWhen && { showWhen }) });
              }}
              onClose={() => {
                setDraft(undefined);
              }}
            />
          )}
        </TileNames>
      ) : null}
      {edited && editedWidget && isArranging ? (
        <TileNames items={items} widgets={registry.widget}>
          {(tiles) =>
            editing?.isOnlyTimes ? (
              <ScheduleDialog
                subject={tiles.find((tile) => tile.id === edited.id)?.name ?? editedWidget.name}
                kind="tile"
                {...(edited.schedule && { schedule: edited.schedule })}
                {...(edited.showWhen && { showWhen: edited.showWhen })}
                {...(edited.shown && { shown: edited.shown })}
                selfId={edited.id}
                tiles={tiles}
                onSave={(when) => {
                  layout.setTileSchedule(edited.id, when);
                  setEditing(undefined);
                }}
                onClose={() => {
                  setEditing(undefined);
                }}
              >
                <TilePreview
                  widget={editedWidget}
                  placement={edited}
                  subject={about}
                  {...(editing.box && { box: editing.box })}
                />
              </ScheduleDialog>
            ) : (
              <TileEditor
                widget={editedWidget}
                frame={frameOf(edited, editedAt, editedWidget)}
                {...(editing?.box && { box: editing.box })}
                tiles={tiles}
                onSave={(settings) => {
                  layout.configure(edited.id, settings);
                }}
                onSchedule={(when) => {
                  layout.setTileSchedule(edited.id, when);
                }}
                onClose={() => {
                  setEditing(undefined);
                }}
              />
            )
          }
        </TileNames>
      ) : null}
    </>
  );
}
