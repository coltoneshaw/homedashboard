import { Box, Group, Stack, TextInput } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconChevronDown, IconChevronRight, IconPlus, IconSearch } from '@tabler/icons-react';
import { Fragment, useEffect, useId, useState } from 'react';
import type { ReactNode } from 'react';
import type { GoalChoice, Output, OutputAnswer } from '@/lib/wire';
import { Button, Dialog, Icon, Panel, pick, Text, Title, WhoDialog } from '@/shared/ds';
import { ChoiceDialog } from './ChoiceDialog';
import type { BoardLayout } from './boardStore';
import type { BoardSubject } from './frame';
import type { Module } from './module';
import { readySettings } from './readyTile';
import type { ReadyTile } from './readyTile';
import classes from './TilePicker.module.css';
import { SampleAnswer } from './sampleAnswer';
import { TilePreview } from './TilePreview';
import { useFamily } from './useFamily';
import { useOutputList } from './useOutputs';
import { useSeen } from './useSeen';
import { useShouldShowParentButtons } from './useShouldShowParentButtons';
import type { Placement, Widget, WidgetMake } from './widget';

interface Offer {
  widget: Widget;
  /**
  The tile it would add.
  */
  placement: Placement;
  /**
  What it is called under its picture.
  */
  label: string;
  /**
  What the picture is drawn with, when that differs from what is added: a
  note is added empty and shown with words on it.
  */
  shown?: unknown;
  /**
  The made-up number the picture draws, in place of asking the server.
  */
  sample?: OutputAnswer;
  /**
  Drawn in place of the tile: the card for making a new thing has no tile yet.
  */
  face?: ReactNode;
}

/**
Whether a card's name is among what was searched for. Nothing searched
for, every card is.
*/
function isFound(label: string, find: string) {
  const words = find.trim().toLocaleLowerCase();
  return words === '' || label.toLocaleLowerCase().includes(words);
}

/**
The picture of a tile that fetches and has no made-up picture of its own:
the gallery never draws the tile itself, which would ask the server.
*/
function StandIn({ name }: { name: string }) {
  return (
    <Panel kind="outlined">
      <Stack align="center" justify="center" h="100%">
        <Text tone="quiet">{name}</Text>
      </Stack>
    </Panel>
  );
}

/**
One thing a parent could add, drawn as it would look on the board, with
the whole card as the button that adds it. The picture is only a picture:
nothing in it can be pressed. It is drawn only once it comes near the
screen; until then it is an empty tile of the same size.
*/
function Card({
  offer,
  subject,
  onPick,
  isSuggested = false,
}: {
  offer: Offer;
  subject: BoardSubject | undefined;
  onPick: (placement: Placement) => void;
  /**
  True for a card in the suggested group, which is named apart from the
  same widget's card under its module.
  */
  isSuggested?: boolean;
}) {
  const { widget, placement, label, shown, sample, face } = offer;
  const { watch, isSeen } = useSeen();
  const drawn: Placement = shown === undefined ? placement : { ...placement, settings: shown };
  const fixed =
    face ??
    (widget.renderPreview === undefined && widget.emptyState !== undefined ? (
      <StandIn name={widget.name} />
    ) : undefined);
  return (
    <Box ref={watch} className={pick(classes, 'card')}>
      <SampleAnswer value={sample}>
        <TilePreview
          widget={widget}
          placement={drawn}
          subject={subject}
          isSmall
          isSample
          face={isSeen ? fixed : <span />}
        />
      </SampleAnswer>
      <Text kind="strong">{label}</Text>
      <Box
        component="button"
        type="button"
        className={pick(classes, 'cover')}
        aria-label={isSuggested ? `Add the suggested ${label}` : `Put ${label} on this page`}
        onClick={() => {
          onPick(placement);
        }}
      />
    </Box>
  );
}

interface OffersProperties {
  widget: Widget;
  layout: BoardLayout;
  subject: BoardSubject | undefined;
  onPick: (placement: Placement) => void;
}

/**
How a card that asks its widget what it offers says how many it found:
counted even while its group is folded, so the counts are always right.
*/
interface CountedProperties {
  find: string;
  /**
  Its group is open: draw the cards. Folded, it only counts.
  */
  isOpen: boolean;
  onCount: (count: number) => void;
}

/**
Tells the gallery how many cards a part found, each time that changes.
*/
function useCount(count: number, onCount: (count: number) => void) {
  useEffect(() => {
    onCount(count);
  }, [count, onCount]);
}

/**
What a widget that is placed once, or once for each thing it shows, could
still put on the board.
*/
function Offers({
  widget,
  layout,
  subject,
  onPick,
  find,
  isOpen,
  onCount,
}: OffersProperties & CountedProperties) {
  const [first] = widget.sizes;
  const found = widget
    .useChoices()
    .filter((choice) => !layout.has(choice.id) && isFound(choice.label, find));
  useCount(found.length, onCount);
  if (!isOpen) return null;
  return found.map((choice) => (
    <Card
      key={choice.id}
      subject={subject}
      onPick={onPick}
      offer={{
        widget,
        label: choice.label,
        placement: {
          id: choice.id,
          widget: widget.id,
          size: choice.size ?? first,
          ...(choice.settings !== undefined && { settings: choice.settings }),
        },
      }}
    />
  ));
}

/**
The first id of its own a widget that can go on a board any number of
times has free.
*/
function freeId(widget: Widget, layout: BoardLayout) {
  let count = 1;
  while (layout.has(`${widget.id}:${count}`)) count += 1;
  return `${widget.id}:${count}`;
}

/**
A widget that can go on the board any number of times: always offered, and
each one added gets the first id of its own that is free.
*/
function OfferAnother({ widget, layout, subject, onPick }: OffersProperties) {
  const [first] = widget.sizes;
  return (
    <Card
      subject={subject}
      onPick={onPick}
      offer={{
        widget,
        label: widget.name,
        placement: { id: freeId(widget, layout), widget: widget.id, size: first },
        ...(widget.preview !== undefined && { shown: widget.preview }),
      }}
    />
  );
}

/**
A card that makes a new thing and places a tile of it: "New goal". Its form
is the module's; closing it places nothing.
*/
function OfferMade({
  widget,
  make,
  subject,
  onPick,
}: {
  widget: Widget;
  make: WidgetMake;
  subject: BoardSubject | undefined;
  onPick: (placement: Placement) => void;
}) {
  const [isMaking, setMaking] = useState(false);
  const [first] = widget.sizes;
  const { Form } = make;
  return (
    <>
      <Card
        subject={subject}
        onPick={() => {
          setMaking(true);
        }}
        offer={{
          widget,
          label: make.label,
          placement: { id: `${widget.id}:new`, widget: widget.id, size: first },
          face: (
            <Panel kind="dashed">
              <Stack align="center" justify="center" h="100%">
                <Icon of={IconPlus} size="xl" tone="quiet" />
              </Stack>
            </Panel>
          ),
        }}
      />
      {isMaking ? (
        <Form
          {...(subject?.kind === 'person' && { personId: Number(subject.id) })}
          onMade={(choice) => {
            setMaking(false);
            onPick({
              id: choice.id,
              widget: widget.id,
              size: choice.size ?? first,
              ...(choice.settings !== undefined && { settings: choice.settings }),
            });
          }}
          onClose={() => {
            setMaking(false);
          }}
        />
      ) : null}
    </>
  );
}

/**
One tile the page suggests, offered as it was given: its id, size and
settings. A widget that is placed once for each thing names it by the
thing's label; one whose thing has gone is not offered.
*/
function Suggestion({
  widget,
  placement,
  subject,
  onPick,
  find,
  isOpen,
  onCount,
}: {
  widget: Widget;
  placement: Placement;
  subject: BoardSubject | undefined;
  onPick: (placement: Placement) => void;
} & CountedProperties) {
  const choice = widget.useChoices().find((each) => each.id === placement.id);
  const label = choice?.label ?? widget.name;
  const isThere = (choice !== undefined || widget.isRepeatable) && isFound(label, find);
  useCount(isThere ? 1 : 0, onCount);
  return isThere && isOpen ? (
    <Card subject={subject} onPick={onPick} offer={{ widget, placement, label }} isSuggested />
  ) : null;
}

/**
A tile already filled in, under the module that brings it. One that is a
person's number is added for the person whose board it is, or asks which of
you first; one that asks for a choice asks it first.
*/
function OfferReady({
  tile,
  output,
  widget,
  layout,
  subject,
  onPick,
  onAsk,
}: {
  tile: ReadyTile;
  output: Output;
  widget: Widget;
  layout: BoardLayout;
  subject: BoardSubject | undefined;
  onPick: (placement: Placement) => void;
  onAsk: (add: (made: Made) => void) => void;
}) {
  const at = (made: Made): Placement => ({
    id: freeId(widget, layout),
    widget: widget.id,
    size: tile.size,
    settings: readySettings(tile, made),
  });
  const whose = subject?.kind === 'person' ? Number(subject.id) : undefined;
  const mine = whose !== undefined && tile.isPersonal === true ? { personId: whose } : {};
  return (
    <Card
      subject={subject}
      onPick={(placement) => {
        if (tile.asks !== undefined || (whose === undefined && tile.isPersonal === true)) {
          onAsk((made) => {
            onPick(at({ ...mine, ...made }));
          });
        } else onPick(placement);
      }}
      offer={{
        widget,
        label: tile.name,
        placement: at(mine),
        ...shownOf(tile, output),
      }}
    />
  );
}

/**
A ready tile's picture: its preview settings, and with a made-up reading,
linked to its number so the picture draws that reading as the tile will.
*/
function shownOf(tile: ReadyTile, output: Output): Pick<Offer, 'shown' | 'sample'> {
  const { sample } = tile;
  if (sample === undefined) return tile.preview === undefined ? {} : { shown: tile.preview };
  const preview = typeof tile.preview === 'object' && tile.preview !== null ? tile.preview : {};
  return {
    shown: { ...preview, [tile.follows.field]: tile.follows.ask },
    sample: {
      key: output.key,
      standing: 'ok',
      name: tile.name,
      detail: '',
      unit: output.unit,
      valueMilli: Math.round(sample.value * 1000),
      ...(sample.of !== undefined && { ofMilli: Math.round(sample.of * 1000) }),
      words: sample.words ?? '',
      ...(sample.status && { status: sample.status }),
    },
  };
}

/**
What adding a ready tile asked for: which of you, or which of its choices.
*/
interface Made {
  personId?: number;
  choice?: string;
}

/**
The key of the group of what the page suggests, beside the modules' ids.
*/
const SUGGESTED = 'suggested';

interface TilePickerProperties {
  isOpen: boolean;
  onClose: () => void;
  layout: BoardLayout;
  /**
  The modules that are on, in order: the gallery is grouped by them.
  */
  modules: readonly Module[];
  /**
  Whether a widget may go on this board at all.
  */
  isOffered: (widget: Widget) => boolean;
  /**
  The one thing the board is for, handed to each picture.
  */
  subject?: BoardSubject;
  /**
  Tiles the page thinks belong on this board, with their settings and
  sizes: the first group, less any already on it or not offered here.
  */
  suggests?: readonly Placement[];
  /**
  Told of each tile the gallery put on the board, after it is there.
  */
  onAdded?: (placement: Placement) => void;
  /**
  Asked first of each tile picked: true when the board opens it to be
  filled in instead, and puts it on only when saved.
  */
  fillIn?: (placement: Placement) => boolean;
}

/**
Everything that could be added to a board, as a gallery: each tile drawn
as it would be on the board, in the shape it starts with and at half the
size, under the module it comes from. What the page suggests comes first.
The search and the kinds of tile, each with how many it holds, stay along
the top. Each kind folds; the first two start open, and a card is drawn
only when its kind is open and it comes near the screen, so the gallery
opens at once. Tapping one adds it and closes the gallery.
*/
export function TilePicker({
  isOpen,
  onClose,
  layout,
  modules,
  isOffered,
  subject,
  suggests = [],
  onAdded,
  fillIn,
}: TilePickerProperties) {
  const [only, setOnly] = useState<string>();
  const searchName = useId();
  // Each count is the button's description, read after its name.
  const countBase = useId();
  const countId = (key: string) => `${countBase}-${key}`;
  // On a phone the search leaves the title line and sits over the kinds.
  const isPhone = useMediaQuery('(max-width: 37.49em)', false, { getInitialValueInEffect: false });
  const [find, setFind] = useState('');
  // The headings folded or opened by hand, against how each would be.
  const [flipped, setFlipped] = useState<ReadonlySet<string>>(new Set());
  // How many cards each widget that asks for its own found, by group and widget.
  const [found, setFound] = useState<Readonly<Record<string, number>>>({});
  const [asking, setAsking] = useState<
    | { add: (made: Made) => void; personIds: readonly number[] }
    | { add: (made: Made) => void; question: string; choices: readonly GoalChoice[] }
  >();
  const { people } = useFamily();
  // Making a thing is offered where the module's own Add would be.
  const canMake = useShouldShowParentButtons();
  const add = (placement: Placement) => {
    onClose();
    if (fillIn?.(placement) === true) return;
    layout.add(placement);
    onAdded?.(placement);
  };
  const widgets = new Map(
    modules.flatMap((module) => module.widgets ?? []).map((widget) => [widget.id, widget]),
  );
  // A ready tile is offered only to a reader the server offers its number,
  // and only for the people the server says that reader may read it for.
  const outputs = new Map(
    useOutputList(isOpen && modules.some((module) => (module.readyTiles ?? []).length > 0)).map(
      (output) => [output.key, output],
    ),
  );
  const whose = subject?.kind === 'person' ? Number(subject.id) : undefined;
  const readableFor = (tile: ReadyTile) => {
    const output = outputs.get(tile.follows.ask.key);
    if (output === undefined) return;
    return output.personIds ?? [];
  };
  // A tile that asks for a choice offers only those the server sent this
  // reader: never an account or a category it was not given.
  const choicesFor = (tile: ReadyTile): readonly GoalChoice[] => {
    if (tile.asks === undefined) return [];
    const { field, tags } = tile.asks;
    const output = outputs.get(tile.follows.ask.key);
    const choices = output?.fields.find((each) => each.key === field)?.choices ?? [];
    return tags === undefined
      ? choices
      : choices.filter((choice) => choice.tag !== undefined && tags.includes(choice.tag));
  };
  const canOffer = (tile: ReadyTile) => {
    const personIds = readableFor(tile);
    if (personIds === undefined) return false;
    if (tile.asks !== undefined) return choicesFor(tile).length > 0;
    if (tile.isPersonal !== true) return true;
    return whose === undefined ? personIds.length > 0 : personIds.includes(whose);
  };
  const readyOf = (module: Module) => {
    const tiles = module.readyTiles ?? [];
    const ready: { tile: ReadyTile; widget: Widget; output: Output }[] = [];
    for (const tile of tiles) {
      const widget = widgets.get(tile.widget);
      const output = outputs.get(tile.follows.ask.key);
      if (widget && output && isOffered(widget) && canOffer(tile))
        ready.push({ tile, widget, output });
    }
    return ready;
  };
  const groups = modules
    .map((module) => ({
      module,
      widgets: (module.widgets ?? []).filter(
        (widget) => !widget.isPlacedByModule && isOffered(widget),
      ),
      ready: readyOf(module),
    }))
    .filter((group) => group.widgets.length > 0 || group.ready.length > 0)
    // What a parent fills in themselves comes first: it is always there to add.
    .toSorted(
      (one, other) =>
        Number(other.widgets.some((widget) => widget.isRepeatable)) -
        Number(one.widgets.some((widget) => widget.isRepeatable)),
    );
  // A suggestion already on the board, from a module that is off, or not for this board is left out.
  const suggested: { widget: Widget; placement: Placement }[] = [];
  for (const placement of suggests) {
    const widget = widgets.get(placement.widget);
    if (widget && !layout.has(placement.id) && isOffered(widget))
      suggested.push({ widget, placement });
  }
  const counter = (key: string) => (count: number) => {
    setFound((now) => (now[key] === count ? now : { ...now, [key]: count }));
  };
  // How many cards each group holds for what was searched for. A card that
  // asks its widget counts itself; the rest are counted here.
  const countOf = ({ module, widgets: offered, ready }: (typeof groups)[number]) => {
    let count = 0;
    for (const widget of offered) {
      if (widget.isRepeatable) {
        if (isFound(widget.name, find)) count += 1;
        continue;
      }
      count += found[`${module.id}/${widget.id}`] ?? 0;
      if (canMake && widget.make && isFound(widget.make.label, find)) count += 1;
    }
    for (const { tile } of ready) if (isFound(tile.name, find)) count += 1;
    return count;
  };
  const counts = new Map(groups.map((group) => [group.module.id, countOf(group)]));
  let suggestedCount = 0;
  if (only === undefined)
    for (const { placement } of suggested)
      suggestedCount += found[`suggested/${placement.id}`] ?? 0;
  let total = 0;
  for (const count of counts.values()) total += count;
  // The first two kinds with something in them start open; a kind picked
  // above, or a search, opens what it shows. A heading folds or opens it.
  const openAtFirst = new Set(
    groups
      .filter(({ module }) => (counts.get(module.id) ?? 0) > 0)
      .slice(0, 2)
      .map(({ module }) => module.id),
  );
  const isOpenNow = (key: string) =>
    (find.trim() !== '' || only === key || key === SUGGESTED || openAtFirst.has(key)) !==
    flipped.has(key);
  const isShown = (key: string, count: number) => count > 0 && (only === undefined || only === key);
  const shownCount = only === undefined ? total : (counts.get(only) ?? 0);
  const close = () => {
    setFind('');
    setOnly(undefined);
    setFlipped(new Set());
    onClose();
  };
  const section = (key: string, name: string, count: number, cards: ReactNode) => {
    const isVisible = isShown(key, count);
    const isOpenHere = isVisible && isOpenNow(key);
    return (
      <Stack key={key} gap="sm" display={isVisible ? undefined : 'none'}>
        <Title order={4}>
          <Button
            kind="bare"
            aria-expanded={isOpenHere}
            leftSection={<Icon of={isOpenHere ? IconChevronDown : IconChevronRight} size="sm" />}
            aria-describedby={countId(`kind-${key}`)}
            rightSection={
              <Text component="span" tone="quiet" id={countId(`kind-${key}`)} aria-hidden>
                {count}
              </Text>
            }
            onClick={() => {
              const next = new Set(flipped);
              if (next.has(key)) next.delete(key);
              else next.add(key);
              setFlipped(next);
            }}
          >
            {name}
          </Button>
        </Title>
        <Group gap="lg" align="flex-start" display={isOpenHere ? undefined : 'none'}>
          {cards}
        </Group>
      </Stack>
    );
  };
  const search = layout.isFollowing ? null : (
    <TextInput
      type="search"
      aria-labelledby={searchName}
      placeholder="Search"
      leftSection={<Icon of={IconSearch} size="sm" tone="quiet" />}
      value={find}
      onChange={(event) => {
        setFind(event.currentTarget.value);
        setFlipped(new Set());
      }}
    />
  );
  return (
    <Dialog
      opened={isOpen}
      onClose={close}
      title={
        <Group gap="lg" wrap="nowrap">
          <span>Add a tile</span>
          {/* Named from outside, so the dialog's own name stays its title. */}
          <span id={searchName} hidden>
            Search tiles
          </span>
          {isPhone ? null : search}
        </Group>
      }
      size="90%"
    >
      {layout.isFollowing ? (
        <Text>This page shows what it has; nothing can be added by hand.</Text>
      ) : (
        <Stack gap="xl">
          <Stack gap="xs" className={pick(classes, 'top')}>
            {isPhone ? search : null}
            <Group
              gap="xs"
              wrap="nowrap"
              role="group"
              aria-label="What kind of tile"
              className={pick(classes, 'kinds')}
            >
              <Button
                kind={only === undefined ? 'primary' : 'quiet'}
                aria-pressed={only === undefined}
                aria-describedby={countId('all')}
                rightSection={
                  <Text component="span" id={countId('all')} aria-hidden>
                    {total}
                  </Text>
                }
                onClick={() => {
                  setOnly(undefined);
                  setFlipped(new Set());
                }}
              >
                Everything
              </Button>
              {groups
                .filter(({ module }) => only === module.id || (counts.get(module.id) ?? 0) > 0)
                .map(({ module }) => (
                  <Button
                    key={module.id}
                    kind={only === module.id ? 'primary' : 'quiet'}
                    aria-pressed={only === module.id}
                    aria-describedby={countId(`only-${module.id}`)}
                    rightSection={
                      <Text component="span" id={countId(`only-${module.id}`)} aria-hidden>
                        {counts.get(module.id) ?? 0}
                      </Text>
                    }
                    onClick={() => {
                      setOnly(module.id);
                      setFlipped(new Set());
                    }}
                  >
                    {module.name}
                  </Button>
                ))}
            </Group>
          </Stack>
          <Stack gap="xl">
            {suggested.length > 0
              ? section(
                  SUGGESTED,
                  'Suggested for this page',
                  suggestedCount,
                  suggested.map(({ widget, placement }) => (
                    <Suggestion
                      key={placement.id}
                      widget={widget}
                      placement={placement}
                      subject={subject}
                      onPick={add}
                      find={find}
                      isOpen={isShown(SUGGESTED, suggestedCount) && isOpenNow(SUGGESTED)}
                      onCount={counter(`suggested/${placement.id}`)}
                    />
                  )),
                )
              : null}
            {groups.map((group) => {
              const { module, widgets: offered, ready } = group;
              const count = counts.get(module.id) ?? 0;
              const isOpenHere = isShown(module.id, count) && isOpenNow(module.id);
              return section(
                module.id,
                module.name,
                count,
                <>
                  {offered.map((widget) =>
                    widget.isRepeatable ? (
                      isOpenHere && isFound(widget.name, find) ? (
                        <OfferAnother
                          key={widget.id}
                          widget={widget}
                          layout={layout}
                          subject={subject}
                          onPick={add}
                        />
                      ) : null
                    ) : (
                      <Fragment key={widget.id}>
                        <Offers
                          widget={widget}
                          layout={layout}
                          subject={subject}
                          onPick={add}
                          find={find}
                          isOpen={isOpenHere}
                          onCount={counter(`${module.id}/${widget.id}`)}
                        />
                        {isOpenHere &&
                        canMake &&
                        widget.make &&
                        isFound(widget.make.label, find) ? (
                          <OfferMade
                            widget={widget}
                            make={widget.make}
                            subject={subject}
                            onPick={add}
                          />
                        ) : null}
                      </Fragment>
                    ),
                  )}
                  {ready
                    .filter(({ tile }) => isOpenHere && isFound(tile.name, find))
                    .map(({ tile, widget, output }) => (
                      <OfferReady
                        key={tile.id}
                        tile={tile}
                        output={output}
                        widget={widget}
                        layout={layout}
                        subject={subject}
                        onPick={add}
                        onAsk={(then) => {
                          setAsking(
                            tile.asks === undefined
                              ? { add: then, personIds: readableFor(tile) ?? [] }
                              : {
                                  add: then,
                                  question: tile.asks.question,
                                  choices: choicesFor(tile),
                                },
                          );
                        }}
                      />
                    ))}
                </>,
              );
            })}
            {shownCount === 0 ? (
              <Text>
                {find.trim() === ''
                  ? 'Everything is already on this page.'
                  : 'No tile is called that.'}
              </Text>
            ) : null}
          </Stack>
        </Stack>
      )}
      <WhoDialog
        opened={asking !== undefined && 'personIds' in asking}
        title="Which of you?"
        people={people.filter(
          (person) =>
            asking !== undefined && 'personIds' in asking && asking.personIds.includes(person.id),
        )}
        onPick={(personId) => {
          asking?.add({ personId });
          setAsking(undefined);
        }}
        onClose={() => {
          setAsking(undefined);
        }}
      />
      <ChoiceDialog
        opened={asking !== undefined && 'choices' in asking}
        title={asking !== undefined && 'question' in asking ? asking.question : ''}
        choices={asking !== undefined && 'choices' in asking ? asking.choices : []}
        onPick={(choice) => {
          asking?.add({ choice });
          setAsking(undefined);
        }}
        onClose={() => {
          setAsking(undefined);
        }}
      />
    </Dialog>
  );
}
