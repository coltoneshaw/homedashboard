import type { QueryClient, QueryExecuteOptions, QueryKey } from '@tanstack/react-query';
import { createElement } from 'react';
import type { ComponentType, ReactNode } from 'react';
import type { Route } from '@/lib/api';
import type { Routes } from '@/lib/routes';
import type { Schedule, ShowWhen, ShownState } from '@/lib/wire';
import type { DayStripTone, TileSize } from '@/shared/ds';
import { LookPicker } from './LookPicker';
import type { Now } from './useNow';

/**
What the server answers when the family has nothing yet, route by route,
keyed like `api()`: `{ 'GET /money/budget': () => ({ ..., categories: [] }) }`.
Typed from the server, so a wrong shape does not compile.
*/
type EmptyState = { [R in Route]?: () => Routes[R]['response'] };

/**
One read a tile makes, made from the query options its own hook runs
(`tileRead`): its key, and the way to fetch it into the cache.
*/
export interface TileRead {
  queryKey: QueryKey;
  fetch: (client: QueryClient) => Promise<unknown>;
}

/**
A tile's read from the query options its hook runs: `tileRead(eventsQuery(from, to))`.
*/
export function tileRead<Data, Key extends QueryKey>(
  options: QueryExecuteOptions<Data, Error, Data, Data, Key>,
): TileRead {
  // Asked once: the client's own retry is for a tile on the screen.
  return {
    queryKey: options.queryKey,
    fetch: (client) => client.query({ ...options, retry: false }),
  };
}

/**
One tile on a board: which widget, what shape, and the widget's own settings.
*/
export interface Placement {
  /**
  Names the tile on its board. A widget that can be placed once uses its
  own id; one that can be placed many times uses the id of the choice.
  */
  id: string;
  widget: string;
  size: TileSize;
  /**
  Whatever the widget keeps for this tile. Read back through the widget's `parse`.
  */
  settings?: unknown;
  /**
  When the tile shows. Left out, always.
  */
  schedule?: Schedule;
  /**
  The number the tile shows only when. The server works out whether it is on.
  */
  showWhen?: ShowWhen;
  /**
  The server's answer to `showWhen` for now. Only `hidden` hides the tile.
  */
  shown?: ShownState;
  /**
  The tile begins a row: nothing after it moves up into room left before it.
  It travels with the tile, and means nothing on the first one.
  */
  isRowStart?: boolean;
}

/**
When a tile shows: its times, the number it shows only when, both or
neither.
*/
export type TileWhen = Pick<Placement, 'schedule' | 'showWhen'>;

/**
One thing a parent can put on a board from a widget: a goal, a room, a person.
*/
interface WidgetChoice {
  /**
  Becomes the placement's id, so the same choice cannot be placed twice.
  */
  id: string;
  label: string;
  settings?: unknown;
  /**
  The shape it starts with. Left out, the widget's first size.
  */
  size?: TileSize;
}

/**
Making a new thing from the gallery: its card's name, and the form that makes
it. The form says what it made as the choice to place, or closes having
placed nothing.
*/
export interface WidgetMake {
  label: string;
  Form: ComponentType<WidgetMakeProperties>;
}

/**
What the form that makes a thing from the gallery is given.
*/
export interface WidgetMakeProperties {
  /**
  The person whose board it is, for a thing that starts out as theirs.
  */
  personId?: number;
  onMade: (choice: WidgetChoice) => void;
  onClose: () => void;
}

export interface WidgetProperties<Settings> {
  settings: Settings;
  /**
  The shape the tile was given, for a widget that draws itself differently when small.
  */
  size: TileSize;
}

/**
One way a tile can be drawn, which a parent picks while arranging.
*/
interface WidgetLook<Settings> {
  /**
  What the pick is kept as, under `look` in the tile's settings. Never reuse
  one for a different look: a tile that kept it would change.
  */
  id: string;
  /**
  What the picker calls it: "Poster", "Plain".
  */
  name: string;
  /**
  Draws the tile in this look. It returns one WidgetTile, or nothing.
  */
  Component: ComponentType<WidgetProperties<Settings>>;
}

interface WidgetSpecBase<Settings> {
  /**
  The tone of the tile, so its bar on the arranging day strip matches it.
  */
  tone?: DayStripTone;
  /**
  "module.name": `goals.goal`.
  */
  id: string;
  /**
  What a parent sees when choosing what to add.
  */
  name: string;
  /**
  The shapes it can take. The first is the one it starts with.
  */
  sizes: readonly [TileSize, ...TileSize[]];
  /**
  Of `sizes`, those a fitted board never steps it down to on its own: a
  parent may still choose them.
  */
  lastSizes?: readonly TileSize[];
  /**
  Turns whatever was stored into settings that are safe to draw with. It
  never throws: a stale or broken value comes back as the defaults.
  */
  parse: (raw: unknown) => Settings;
  /**
  For a widget that can be placed many times: everything it could show
  right now. A placement whose choice has gone is left off the board. Leave
  out for a widget that is placed once.
  */
  useChoices?: () => readonly WidgetChoice[];
  /**
  For a widget with `useChoices` whose choices come from an answer that is not
  in yet (the family): it is drawn while there are none, and says itself that it
  is waiting or has failed, instead of the board leaving the tile off until the
  answer comes. With choices, one that is not among them is still left off.
  */
  isDrawnWhileChoosing?: boolean;
  /**
  For a widget with `useChoices`: a way to make a new thing from the gallery
  and place a tile of it, as "New goal". It is offered where the screen shows
  a parent's buttons, as the module's own Add is.
  */
  make?: WidgetMake;
  /**
  It can go on one board as many times as a parent likes, each tile with
  its own settings: a note, a countdown. Each one added gets an id of its
  own. Not for a widget with `useChoices`, whose tiles are named by what
  they show.
  */
  isRepeatable?: boolean;
  /**
  A module places it itself, with settings only it knows (a project's Coming
  tile): it is left out of the gallery. A board that has it still draws it.
  */
  isPlacedByModule?: boolean;
  /**
  What it is drawn with in the gallery a parent adds tiles from, for a
  widget that starts empty: a note with words on it. Left out, it is drawn
  as it would be added.
  */
  preview?: Settings;
  /**
  The tile with made-up content, for the gallery a parent adds tiles from.
  For a widget whose real content has to be fetched: the gallery then shows
  what the tile is for at once, and never the family's own things. Left
  out, the gallery draws the tile itself. It is handed the card's settings
  and size, so a card named for one thing draws that thing.
  */
  Preview?: ComponentType<{ settings: Settings; size: TileSize }>;
  /**
  Sample answers for the routes the tile fetches, as the server gives them
  when there is nothing to show. The tile checklist test draws the tile
  against them and fails if it is blank, crashes or asks for anything else.
  Declare it for every tile that fetches; leave out for one that does not.
  */
  emptyState?: EmptyState;
  /**
  The fields its settings are made of, when they are (`fieldSettings` gives
  this with `parse` and `Settings`). The catalogue lists them.
  */
  fields?: readonly { key: string; label: string; kind: string }[];
  /**
  It shows one person's things, so it is only offered on a board that is
  one person's. It reads who from `useFrame().personId`. The same as
  `subject: 'person'`.
  */
  isPersonal?: boolean;
  /**
  The kind of thing it shows, when it shows one thing: 'person' or
  '<module>.<noun>'. It is then offered only on a board for one thing of
  that kind, and reads which from `useFrame().subject`. Left out, it is
  offered on any board.
  */
  subject?: string;
  /**
  True for a widget only the parents should see, such as the budget. It is
  offered only on a board that is itself behind the parent PIN.
  */
  isParentsOnly?: boolean;
  /**
  The ids of other modules that must be switched on for it to be offered:
  a tile that reads two modules. While any of them is off it is left out
  of the gallery and skipped on a board, with its place kept, just as when
  its own module is off. It is about the switch only: a module whose page
  is kept from the reader is still on.
  */
  needsModules?: readonly string[];
  /**
  The outputs it reads, by key, such as `fitness.miles` (GET /outputs). While
  any of them is not offered to this reader (its module is off, its outside
  system is not connected, or a parent keeps it from them) the widget is left
  out of the gallery and skipped on a board, with its place kept. Until the
  list has answered, or when it fails, the widget stays: only a clear no
  leaves it out.
  */
  needsOutputs?: readonly string[];
  /**
  The notice types that are this tile's own, such as `house.doorbell`. What
  is up of those types is added to the tile's coral count. Name a type only
  when the tile does not already count the same things itself.
  */
  notices?: readonly string[];
  /**
  The outside systems it reads, by the key of the integration a module
  declares (`docs/integrations.md`). With none of them on (not set up, or
  not connected) the widget is left out of the gallery and skipped on the
  wall, and its place is kept. A widget fed by several shows when any one is
  on. One that is on but failing keeps its widgets: the tile shows the error.
  Leave out for a widget that needs no outside system.
  */
  needs?: readonly string[];
  /**
  The panel a parent changes this tile's settings in, while arranging,
  shown beside the tile itself. It is
  given the settings as `parse` read them and calls `onChange` with the new
  ones, which the board keeps with the tile. Leave out for a widget with
  nothing to set.
  */
  Settings?: ComponentType<SettingsProperties<Settings>>;
  /**
  What the tile reads from the server, given its settings and the household's
  now: the same query options its own hooks run (one source, which the hooks
  call too). A board a reader may open next is fetched from these before it
  is opened (`docs/widgets.md`), so leave out what the tile does not read on
  its first draw. Leave out for a tile that reads nothing.
  */
  reads?: (settings: Settings, now: Now) => readonly TileRead[];
}

type WidgetSpec<Settings> = WidgetSpecBase<Settings> &
  (
    | {
        /**
        Draws the tile. It returns one WidgetTile, or nothing when it has nothing to say.
        */
        Component: ComponentType<WidgetProperties<Settings>>;
        looks?: never;
      }
    | {
        /**
        The ways the tile can be drawn, for a widget with more than one. A
        parent picks one while arranging and it is kept as `look` in the
        tile's settings; `parse` need not read it. The first is the one a
        tile starts in, and the one it falls back to when what it kept is
        not listed any more. Changing which is first changes every tile that
        never picked.
        */
        looks: readonly [WidgetLook<Settings>, ...WidgetLook<Settings>[]];
        Component?: never;
      }
  );

/**
What a widget's settings panel is given.
*/
export interface SettingsProperties<Settings> {
  settings: Settings;
  /**
  Keeps the new settings with the tile.
  */
  onChange: (next: Settings) => void;
  /**
  Shows what is being chosen before it is kept: the tile beside the panel
  redraws with it. A panel that keeps each answer as it is given need not call it.
  */
  onDraft?: (next: Settings) => void;
  /**
  Leaves without keeping anything, when the panel is somewhere that can be left.
  */
  onCancel?: () => void;
}

/**
A widget as the board sees it, with its settings type folded away.
*/
export interface Widget {
  id: string;
  tone?: DayStripTone;
  name: string;
  sizes: readonly [TileSize, ...TileSize[]];
  lastSizes?: readonly TileSize[];
  isRepeatable: boolean;
  isPlacedByModule: boolean;
  /**
  Its tiles are named by what they show (`useChoices`), not by the widget.
  */
  hasChoices: boolean;
  make?: WidgetMake;
  /**
  The settings it is drawn with in the gallery, when it has some of its own for that.
  */
  preview?: unknown;
  /**
  Draws it with made-up content for the gallery, when it has a picture of its own for that.
  */
  renderPreview?: (placement: Placement) => ReactNode;
  /**
  What the server answers when there is nothing to show, for the checklist test.
  */
  emptyState?: EmptyState;
  /**
  What a parent can set on one tile, by the name each field is kept under.
  */
  fields: readonly { key: string; label: string; kind: string }[];
  /**
  Every key its settings keep, fields or not: the keys `parse` gives for
  nothing stored, since it returns each key with its default.
  */
  settingKeys: readonly string[];
  /**
  The kind of thing it shows, when it shows one thing.
  */
  subject?: string;
  /**
  True exactly when its subject is 'person'.
  */
  isPersonal: boolean;
  isParentsOnly: boolean;
  /**
  The ids of other modules that must be on for it to be offered. Empty for most.
  */
  needsModules: readonly string[];
  /**
  The output keys it reads; with any not offered it is left out. Empty for most.
  */
  needsOutputs: readonly string[];
  /**
  The integration keys it reads; with none on it is left out. Empty for most.
  */
  needs: readonly string[];
  notices: readonly string[];
  /**
  The ways it can be drawn, by id and name, the first being the one a tile
  starts in. Empty for a widget with one way.
  */
  looks: readonly { id: string; name: string }[];
  useChoices: () => readonly WidgetChoice[];
  isDrawnWhileChoosing: boolean;
  /**
  What one tile reads on its first draw, for fetching a board before it is
  opened. Empty for a widget that reads nothing or says nothing.
  */
  readsFor: (placement: Placement, now: Now) => readonly TileRead[];
  render: (placement: Placement) => ReactNode;
  /**
  Draws the settings panel for one tile. Absent for a widget with nothing to set.
  */
  renderSettings?: (
    placement: Placement,
    onChange: (next: unknown) => void,
    onDraft?: (next: unknown) => void,
    onCancel?: () => void,
  ) => ReactNode;
}

// settingKeysOf is the keys of what a parse gave, sorted by name.
function settingKeysOf(settings: unknown): readonly string[] {
  return settings !== null && typeof settings === 'object' && !Array.isArray(settings)
    ? Object.keys(settings).toSorted((a, b) => a.localeCompare(b))
    : [];
}

/**
Declares something a module can put in a tile.
*/
export function defineWidget<Settings>(spec: WidgetSpec<Settings>): Widget {
  const { Preview, Settings, parse } = spec;
  if (spec.isPersonal === true && spec.subject !== undefined && spec.subject !== 'person')
    throw new Error(`${spec.id}: a personal widget is for a person, not for a ${spec.subject}`);
  const subject = spec.subject ?? (spec.isPersonal === true ? 'person' : undefined);
  const looks = spec.looks ?? [];
  // The look a tile kept, or the first when it kept none or one no longer listed.
  const drawnBy = (raw: unknown): ComponentType<WidgetProperties<Settings>> => {
    if (spec.looks === undefined) return spec.Component;
    const kept = lookKept(raw);
    return (spec.looks.find((look) => look.id === kept) ?? spec.looks[0]).Component;
  };
  const once: readonly WidgetChoice[] = [{ id: spec.id, label: spec.name }];
  const widget: Widget = {
    id: spec.id,
    name: spec.name,
    ...(spec.tone && { tone: spec.tone }),
    sizes: spec.sizes,
    ...(spec.lastSizes && { lastSizes: spec.lastSizes }),
    isRepeatable: spec.isRepeatable ?? false,
    isPlacedByModule: spec.isPlacedByModule ?? false,
    hasChoices: spec.useChoices !== undefined,
    ...(spec.make && { make: spec.make }),
    ...(spec.emptyState && { emptyState: spec.emptyState }),
    ...(spec.preview !== undefined && { preview: spec.preview }),
    fields: (spec.fields ?? []).map(({ key, label, kind }) => ({ key, label, kind })),
    settingKeys: settingKeysOf(parse(undefined)),
    ...(subject !== undefined && { subject }),
    isPersonal: subject === 'person',
    isParentsOnly: spec.isParentsOnly ?? false,
    needsModules: spec.needsModules ?? [],
    needsOutputs: spec.needsOutputs ?? [],
    needs: spec.needs ?? [],
    notices: spec.notices ?? [],
    looks: looks.map(({ id, name }) => ({ id, name })),
    useChoices: spec.useChoices ?? (() => once),
    isDrawnWhileChoosing: spec.isDrawnWhileChoosing ?? false,
    readsFor: (placement, now) => spec.reads?.(parse(placement.settings), now) ?? [],
    render: (placement) =>
      createElement(drawnBy(placement.settings), {
        settings: parse(placement.settings),
        size: placement.size,
      }),
    ...(Preview && {
      renderPreview: (placement: Placement) =>
        createElement(Preview, { settings: parse(placement.settings), size: placement.size }),
    }),
    ...((Settings !== undefined || looks.length > 1) && {
      renderSettings: (placement, onChange, onDraft, onCancel) =>
        looks.length > 1
          ? createElement(LookPicker, {
              widget,
              placement,
              kept: lookKept(placement.settings),
              onChange,
              ...(onDraft && { onDraft }),
              ...(onCancel && { onCancel }),
              ...(Settings && {
                renderOwn: (own: SettingsProperties<unknown>) =>
                  createElement(Settings, {
                    settings: parse(own.settings),
                    onChange: own.onChange,
                    ...(own.onDraft && { onDraft: own.onDraft }),
                    ...(own.onCancel && { onCancel: own.onCancel }),
                  }),
              }),
            })
          : Settings &&
            createElement(Settings, {
              settings: parse(placement.settings),
              onChange,
              ...(onDraft && { onDraft }),
              ...(onCancel && { onCancel }),
            }),
    }),
  };
  return widget;
}

/**
The look a tile kept in its settings, when it kept one.
*/
function lookKept(raw: unknown): string | undefined {
  if (typeof raw !== 'object' || raw === null || !('look' in raw)) return undefined;
  return typeof raw.look === 'string' ? raw.look : undefined;
}

/**
For a widget with nothing to keep per tile.
*/
export function noSettings(): Record<string, never> {
  return {};
}
