import {
  Box,
  Divider,
  Group,
  Indicator,
  Popover,
  Stack,
  UnstyledButton,
  VisuallyHidden,
} from '@mantine/core';
import { IconDots, IconMicrophone, IconUser, IconVolume } from '@tabler/icons-react';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Link, useNavigate } from 'react-router';
import { Icon } from '../base/Icon';
import type { IconPicture } from '../base/Icon';
import { Button } from '../base/Button';
import { IconButton } from '../base/IconButton';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { PersonAvatar } from '../people/PersonAvatar';
import classes from './Dock.module.css';
import { useIsArranging } from './arranging';
import { DOCK_LAST_STEP, DOCK_STEPS, areFacesTouching, fitLinks, wordsFor } from './dockFit';
import { DockAddButton } from './DockAdd';
import type { DockAdd } from './DockAdd';

export type { DockAdd } from './DockAdd';

/**
One place the dock leads to: a module's screen.
*/
export interface DockItem {
  to: string;
  label: string;
  icon: IconPicture;
  /**
  How many things on that screen want a look. Drawn as a coral count on the icon.
  */
  count?: number;
  /**
  A button, not a screen: tapping it does this and `to` only names it (a
  parent's New board).
  */
  onPress?: () => void;
  /**
  Always under More, at any width: the boards past the first few a parent made.
  */
  isMore?: boolean;
}

interface DockPerson {
  id: number;
  name: string;
  color: string;
  left: number;
}

/**
Where a face leads on a screen, and whose page is being shown.
*/
export interface DockFaces {
  href: (id: number) => string;
  /**
  Whose page this screen is showing: their face is marked.
  */
  activeId?: number;
}

/**
Who is here on this screen, and what a tap on a face and Done do. The shell
fills it from the session; the dock only draws it.
*/
export interface DockHere {
  /**
  Who is signed in on this screen. Their face sits apart, in a pill with
  their name beside Done.
  */
  personId?: number;
  /**
  The kid a parent who is here is acting for: their face is ringed in the
  row, and the pill reads "Alex for Fi".
  */
  actingForId?: number;
  /**
  A face was tapped. The shell decides what that does; `go` opens that
  person's page, once they may see it.
  */
  onFace: (id: number, go: () => void) => void;
  /**
  Done was tapped: being here ends.
  */
  onDone: () => void;
}

const meDefault: DockFaces = {
  href: (id) => `/me/${String(id)}`,
};

interface DockProperties {
  /**
  The path of the screen being shown, to mark its item.
  */
  active: string;
  /**
  The screens, in order. They come from the modules that are switched on.
  */
  items: readonly DockItem[];
  /**
  Called with a screen's address when someone is about to open it: a
  pointer over its item, a focus, a touch starting.
  */
  onIntent?: (to: string) => void;
  people: readonly DockPerson[];
  /**
  Talk to me, as an icon: drawn only when there is something to talk to.
  */
  onTalk?: () => void;
  /**
  What Add offers, from any screen. Add has its own place after More, the
  size of the other items, and never folds under More. Empty, no Add.
  */
  adds?: readonly DockAdd[];
  /**
  Read to me, as an icon, and whether it is on: drawn only when there is
  something that reads.
  */
  onToggleReading?: () => void;
  isReading?: boolean;
  /**
  Where a face leads on this screen. Left out, each person's own
  dashboard. A screen that can show itself for one person (Goals) points
  them at that instead.
  */
  faces?: DockFaces;
  /**
  Who is here. Left out, nobody, and a face does nothing.
  */
  here?: DockHere;
  /**
  What the person signed in can set for this screen (phone notices), drawn
  under More after the voice group. Left out, nothing.
  */
  personControls?: ReactNode;
}

/**
What a dock link shows: its icon, its word under it (or only for a screen
reader once the dock is too narrow), and its count.
*/
function LinkFace({ item, isQuiet }: { item: DockItem; isQuiet: boolean }) {
  const label = (
    <Text size="sm" kind="strong" inherit={false} className={pick(classes, 'label')}>
      {item.label}
    </Text>
  );
  return (
    <Indicator color="coral" size="lg" label={item.count ?? 0} disabled={(item.count ?? 0) <= 0}>
      <Stack gap={0} align="center">
        <Icon of={item.icon} className={pick(classes, 'icon')} />
        {isQuiet ? <VisuallyHidden>{item.label}</VisuallyHidden> : label}
      </Stack>
    </Indicator>
  );
}

function widthOf(element: Element | null | undefined): number {
  return element?.getBoundingClientRect().width ?? 0;
}

/**
The whole box of a face: its button and whatever hangs off it, such as a count.
*/
function boxOf(face: Element): { left: number; right: number } {
  let { left, right } = face.getBoundingClientRect();
  // The ring around whoever is here is part of the face's box.
  const ring = getComputedStyle(face);
  if (ring.outlineStyle !== 'none') {
    const reach =
      (Number(ring.outlineWidth.replace(/px$/, '')) || 0) +
      (Number(ring.outlineOffset.replace(/px$/, '')) || 0);
    left -= reach;
    right += reach;
  }
  for (const part of face.querySelectorAll('*')) {
    const box = part.getBoundingClientRect();
    if (box.width === 0) continue;
    left = Math.min(left, box.left);
    right = Math.max(right, box.right);
  }
  return { left, right };
}

function gapOf(element: Element): number {
  return Number(getComputedStyle(element).columnGap.replace(/px$/, '')) || 0;
}

/**
The bar along the bottom of every wall screen: where to go, the two voice
buttons and the faces. It sits low so the kids can reach it [DEV-11].

A face is the shell's to decide (`useHere`): a tap that signs someone in
leaves the page as it is, and a tap by whoever is here opens a page.
Whoever is signed in sits apart from the row, in a pill with their name
beside Done; tapping it opens their own page.

It is one row at every width and is never wider than the box it is in. It
measures itself: the page links that do not fit go under More, and the
controls fold in the order `DOCK_STEPS` gives, so every screen stays one tap
or two away. More is there only while something is in it.
*/
export function Dock({
  active,
  items: given,
  onIntent,
  people,
  isReading = false,
  onToggleReading,
  onTalk,
  adds = [],
  faces = meDefault,
  here,
  personControls,
}: DockProperties) {
  const navigate = useNavigate();
  const items = given.filter((item) => item.isMore !== true);
  const always = given.filter((item) => item.isMore === true);
  const nameOf = (id: number | undefined) => people.find((person) => person.id === id)?.name;
  const hereName = nameOf(here?.personId);
  const forName = nameOf(here?.actingForId);
  const forId = forName === undefined ? here?.personId : here?.actingForId;
  let words = 'Tap your face';
  if (hereName !== undefined)
    words = forName === undefined ? hereName : `${hereName} for ${forName}`;
  const me =
    here && hereName !== undefined ? people.find((p) => p.id === here.personId) : undefined;
  const row = me ? people.filter((person) => person.id !== me.id) : people;
  const tap = (id: number) => {
    here?.onFace(id, () => {
      void navigate(faces.href(id));
    });
  };

  const panelReference = useRef<HTMLDivElement>(null);
  const rowReference = useRef<HTMLDivElement>(null);
  const controlsReference = useRef<HTMLDivElement>(null);
  const voiceReference = useRef<HTMLDivElement>(null);
  const plusReference = useRef<HTMLDivElement>(null);
  const measureReference = useRef<HTMLDivElement>(null);
  const facesReference = useRef<HTMLDivElement>(null);
  const [step, setStep] = useState(0);
  const [isMoreOpen, setIsMoreOpen] = useState(false);
  const [shown, setShown] = useState<readonly number[]>(() => items.map((_, index) => index));
  const [wordy, setWordy] = useState<readonly number[]>([]);
  const [width, setWidth] = useState(0);
  const lastWidth = useRef(0);

  // What is in the dock changed, or what sets the width of its parts (a count's
  // badge, the name beside the faces): fold again from the start.
  // While a board is arranged the dock goes quiet: its page links stay and Done goes (the arranging pill has its own).
  const isArranging = useIsArranging();
  const shape = [
    items.map((item) => `${item.to}:${String(item.count ?? 0)}`).join(' '),
    String(always.length),
    String(adds.length),
    String(people.length),
    String(forId),
    String(isArranging),
    words,
  ].join('/');
  const [seenShape, setSeenShape] = useState(shape);
  if (seenShape !== shape) {
    setSeenShape(shape);
    setStep(0);
  }

  useEffect(() => {
    const panel = panelReference.current;
    if (!panel || typeof ResizeObserver === 'undefined') return;
    const observer = new ResizeObserver(() => {
      const next = Math.round(widthOf(panel));
      if (next === lastWidth.current) return;
      lastWidth.current = next;
      setWidth(next);
      setStep(0);
    });
    observer.observe(panel);
    return () => {
      observer.disconnect();
    };
  }, []);

  const hasAdd = adds.length > 0;
  const hasVoice = onTalk !== undefined || onToggleReading !== undefined;
  const activeIndex = items.findIndex((item) => item.to === active);
  useLayoutEffect(() => {
    const row = rowReference.current;
    const measure = measureReference.current;
    if (!row || !measure) return;
    const all = [...measure.children].map((child) => widthOf(child));
    // Every link with its words, then More, then every link without them.
    const fullWidths = all.slice(0, items.length);
    const moreWidth = all[items.length] ?? 0;
    const quietWidths = all.slice(items.length + 1);
    const widths = step >= DOCK_LAST_STEP ? quietWidths : fullWidths;
    // The voice icons sit at the end of the page list, after More: their room is not the links'.
    const voice = voiceReference.current;
    const voiceRoom = voice ? widthOf(voice) + gapOf(row) : 0;
    const gap = gapOf(measure);
    // Add never folds: its room, and the links' gap before it, are never the links'.
    const add = plusReference.current;
    const plusRoom = add ? widthOf(add) + gap : 0;
    const room =
      widthOf(row) - widthOf(controlsReference.current) - gapOf(row) - voiceRoom - plusRoom;
    const needs = widths[Math.max(activeIndex, 0)] ?? 0;
    // More is there for the boards that are always under it and for the voice buttons once they fold; otherwise only if a link has to go under it.
    const hasMore = always.length > 0 || (step >= DOCK_STEPS.voiceInMore && hasVoice);
    const plain = fitLinks(widths, hasMore ? room - moreWidth - gap : room, gap, activeIndex);
    const next =
      hasMore || plain.length === items.length
        ? plain
        : fitLinks(widths, room - moreWidth - gap, gap, activeIndex);
    // While page links are under More, the controls give up their words first;
    // they shrink past that only when not even this page's link fits.
    const isCrowded = next.length < items.length && step < DOCK_STEPS.quietHint;
    // Faces that touch are as crowded as links that do not fit: the dock folds on until they clear each other, or are under Who.
    const faceBoxes = [...(facesReference.current?.querySelectorAll('button[data-size]') ?? [])]
      .map((face) => boxOf(face))
      .filter((box) => box.right > box.left);
    // Getting to the other screens matters more than the faces: the dock folds on, the faces under Who last, until every page link is in the row. So it never shows fewer links at a wider width than at a narrower one.
    const isStarved = next.length < items.length;
    const isTouching = step < DOCK_STEPS.facesInWho && areFacesTouching(faceBoxes, 0);
    if (step < DOCK_LAST_STEP && (isTouching || isStarved || isCrowded || room < needs)) {
      setStep(step + 1);
      return;
    }
    if (next.join(' ') !== shown.join(' ')) setShown(next);
    // At the last step the links are icons, and the room left over gives words back.
    if (step < DOCK_LAST_STEP) return;
    const hasRoomForMore = hasMore || plain.length < items.length;
    const given = wordsFor(
      fullWidths,
      quietWidths,
      next,
      hasRoomForMore ? room - moreWidth - gap : room,
      gap,
      activeIndex,
    );
    if (given.join(' ') !== wordy.join(' ')) setWordy(given);
  }, [
    activeIndex,
    items.length,
    step,
    shown,
    wordy,
    width,
    shape,
    always.length,
    hasVoice,
    hasAdd,
  ]);

  const hasFolded = (of: number) => step >= of;
  const areLinksQuiet = hasFolded(DOCK_STEPS.quietLinks);
  const visible = items.filter((_, index) => shown.includes(index));
  const tucked = [...items.filter((_, index) => !shown.includes(index)), ...always];
  const tuckedCount = tucked.reduce((total, item) => total + (item.count ?? 0), 0);
  const tuckedWords = tuckedCount > 0 ? `, ${String(tuckedCount)} to look at` : '';
  const faceSize: 'lg' | 'md' = hasFolded(DOCK_STEPS.smallerFaces) ? 'md' : 'lg';
  // Past the last room for the faces and their counts: the row is under Who; the pill stays.
  const areFacesFolded = hasFolded(DOCK_STEPS.facesInWho);
  let facesGap: 'xs' | 'sm' | 'md' | 'lg' | 'xl' = 'xl';
  if (hasFolded(DOCK_STEPS.smallerFaces)) facesGap = 'lg';
  if (areFacesFolded) facesGap = 'md';
  const othersLeft = row.reduce((total, person) => total + person.left, 0);
  const isShowing = (id: number) => faces.activeId === id || faces.href(id) === active;

  const faceButton = (person: DockPerson, size: 'lg' | 'md') => {
    const isFor = person.id === forId;
    return (
      <UnstyledButton
        key={person.id}
        aria-label={person.name}
        aria-pressed={isFor}
        aria-current={isShowing(person.id) ? 'page' : undefined}
        data-size={size}
        className={pick(classes, 'face')}
        onClick={() => {
          tap(person.id);
        }}
      >
        <PersonAvatar name={person.name} color={person.color} size={size} left={person.left} />
      </UnstyledButton>
    );
  };

  // Drawn as the page icons are: no ring, the same size, tone and touch target. Read to me is on in
  // the theme's active color, as the current page is.
  const talk = onTalk ? (
    <UnstyledButton aria-label="Talk to me" className={pick(classes, 'item')} onClick={onTalk}>
      <Stack gap={0} align="center">
        <Icon of={IconMicrophone} className={pick(classes, 'icon')} />
        {areLinksQuiet ? null : (
          <Text size="sm" kind="strong" inherit={false} className={pick(classes, 'label')}>
            Talk
          </Text>
        )}
      </Stack>
    </UnstyledButton>
  ) : null;
  const read = onToggleReading ? (
    <UnstyledButton
      aria-label="Read to me"
      aria-pressed={isReading}
      className={pick(classes, 'item')}
      onClick={onToggleReading}
    >
      <Icon of={IconVolume} className={pick(classes, 'icon')} />
    </UnstyledButton>
  ) : null;
  // More is a tab like the rest: its icon with the word under it, folding with the other tabs' words.
  const moreItem: DockItem = {
    to: '#more',
    label: 'More',
    icon: IconDots,
    ...(tuckedCount > 0 && { count: tuckedCount }),
  };
  const moreFace = (
    <>
      <LinkFace item={moreItem} isQuiet={areLinksQuiet} />
      <VisuallyHidden> pages{tuckedWords}</VisuallyHidden>
    </>
  );
  const isPillQuiet = hasFolded(DOCK_STEPS.smallerFaces);
  const pill = me ? (
    <UnstyledButton
      aria-label={`Signed in: ${words}`}
      aria-current={isShowing(me.id) ? 'page' : undefined}
      data-quiet={isPillQuiet || undefined}
      className={pick(classes, 'pill')}
      onClick={() => {
        tap(me.id);
      }}
    >
      <Group gap="xs" wrap="nowrap">
        <PersonAvatar name={me.name} color={me.color} size={faceSize} left={me.left} />
        {isPillQuiet ? null : (
          <Text size="sm" kind="strong" className={pick(classes, 'words')}>
            {words}
          </Text>
        )}
      </Group>
    </UnstyledButton>
  ) : null;

  const menu: ReactNode[] = [];
  if (tucked.length > 0)
    menu.push(
      <Stack gap="xs" key="links">
        {tucked.map((item) => {
          const shared = {
            kind: 'bare',
            size: 'md',
            justify: 'start',
            leftSection: <Icon of={item.icon} />,
            'aria-current': item.to === active ? 'page' : undefined,
            ...((item.count ?? 0) > 0 && {
              rightSection: (
                <Text size="sm" kind="strong">
                  {String(item.count)}
                </Text>
              ),
            }),
          } as const;
          return item.onPress ? (
            <Button key={item.to} {...shared} onClick={item.onPress}>
              {item.label}
            </Button>
          ) : (
            <Button key={item.to} {...shared} component={Link} to={item.to}>
              {item.label}
            </Button>
          );
        })}
      </Stack>,
    );
  if (hasVoice && hasFolded(DOCK_STEPS.voiceInMore))
    menu.push(
      <Stack gap="xs" key="voice">
        {onTalk ? (
          <Button
            kind="family"
            size="md"
            justify="start"
            leftSection={<Icon of={IconMicrophone} />}
            onClick={onTalk}
          >
            Talk to me
          </Button>
        ) : null}
        {onToggleReading ? (
          <Button
            kind={isReading ? 'primary' : 'quiet'}
            size="md"
            justify="start"
            leftSection={<Icon of={IconVolume} />}
            aria-pressed={isReading}
            onClick={onToggleReading}
          >
            Read to me
          </Button>
        ) : null}
      </Stack>,
    );
  if (personControls !== undefined)
    menu.push(
      <Stack gap="xs" key="person">
        {personControls}
      </Stack>,
    );

  return (
    <Panel
      ref={panelReference}
      component="nav"
      aria-label="Screens"
      // What sits just above the dock (arranging's corner pill) finds its top by this.
      data-dock
      p="sm"
      radius="xl"
      className={pick(classes, 'dock')}
    >
      <Group
        ref={rowReference}
        justify="space-between"
        gap="sm"
        wrap="nowrap"
        className={pick(classes, 'bar')}
        data-step={step}
        data-last={step === DOCK_LAST_STEP || undefined}
      >
        <Group gap="xs" wrap="nowrap" className={pick(classes, 'items')}>
          {visible.map((item) => {
            const face = (
              <>
                <LinkFace
                  item={item}
                  isQuiet={areLinksQuiet && !wordy.includes(items.indexOf(item))}
                />
                {(item.count ?? 0) > 0 ? (
                  <VisuallyHidden>{`, ${String(item.count)} to look at`}</VisuallyHidden>
                ) : null}
              </>
            );
            const current = item.to === active ? 'page' : undefined;
            return item.onPress ? (
              <UnstyledButton
                key={item.to}
                onClick={item.onPress}
                className={pick(classes, 'item')}
                aria-current={current}
              >
                {face}
              </UnstyledButton>
            ) : (
              <UnstyledButton
                key={item.to}
                component={Link}
                to={item.to}
                className={pick(classes, 'item')}
                aria-current={current}
                {...(onIntent && {
                  onPointerEnter: () => {
                    onIntent(item.to);
                  },
                  onPointerDown: () => {
                    onIntent(item.to);
                  },
                  onFocus: () => {
                    onIntent(item.to);
                  },
                })}
              >
                {face}
              </UnstyledButton>
            );
          })}
          {menu.length === 0 ? null : (
            <Popover
              position="top-end"
              shadow="md"
              withinPortal
              opened={isMoreOpen}
              onClose={() => {
                setIsMoreOpen(false);
              }}
            >
              <Popover.Target>
                <UnstyledButton
                  onClick={() => {
                    setIsMoreOpen((was) => !was);
                  }}
                  className={pick(classes, 'item')}
                  aria-label={`More pages${tuckedWords}`}
                  aria-current={tucked.some((item) => item.to === active) ? 'page' : undefined}
                >
                  {moreFace}
                </UnstyledButton>
              </Popover.Target>
              {/* A long list scrolls inside the window instead of running off its top. */}
              <Popover.Dropdown className={pick(classes, 'moreList')}>
                <Stack
                  gap="xs"
                  onClick={(event) => {
                    // What is picked from More has done its job: the list goes, so it never covers what that opens.
                    if (event.target instanceof Element && event.target.closest('button, a'))
                      setIsMoreOpen(false);
                  }}
                >
                  {menu.flatMap((part, index) =>
                    index === 0 ? [part] : [<Divider key={`divider-${String(index)}`} />, part],
                  )}
                </Stack>
              </Popover.Dropdown>
            </Popover>
          )}
          {hasAdd ? (
            <Group ref={plusReference} gap="xs" wrap="nowrap">
              <DockAddButton adds={adds} isQuiet={areLinksQuiet} />
            </Group>
          ) : null}
          {!hasVoice || hasFolded(DOCK_STEPS.voiceInMore) ? null : (
            <Group ref={voiceReference} gap="xs" wrap="nowrap">
              {talk}
              {read}
            </Group>
          )}
        </Group>
        <Group
          ref={controlsReference}
          // With the links as icons the controls close up to the links' gap, so this page's link keeps its place beside Add.
          gap={areLinksQuiet ? 'xs' : 'sm'}
          wrap="nowrap"
          className={pick(classes, 'controls')}
        >
          {me || hasFolded(DOCK_STEPS.quietHint) ? null : (
            <Text size="sm" kind="strong" className={pick(classes, 'words')}>
              {words}
            </Text>
          )}
          <Group
            ref={facesReference}
            gap={facesGap}
            wrap="nowrap"
            className={pick(classes, 'faces')}
          >
            {areFacesFolded ? null : row.map((person) => faceButton(person, faceSize))}
            {areFacesFolded && row.length > 0 ? (
              <Popover position="top-end" shadow="md" withinPortal>
                <Popover.Target>
                  <Indicator color="coral" size="lg" label={othersLeft} disabled={othersLeft <= 0}>
                    <IconButton
                      size="input-lg"
                      kind="quiet"
                      label={`Who${othersLeft > 0 ? `, ${String(othersLeft)} to look at` : ''}`}
                      icon={IconUser}
                    />
                  </Indicator>
                </Popover.Target>
                <Popover.Dropdown>
                  <Group gap="md" wrap="nowrap" className={pick(classes, 'faces')}>
                    {row.map((person) => faceButton(person, 'lg'))}
                  </Group>
                </Popover.Dropdown>
              </Popover>
            ) : null}
          </Group>
          {here && pill ? (
            <>
              <Divider orientation="vertical" />
              {pill}
              {isArranging ? null : (
                <Button
                  size={areLinksQuiet ? 'md' : 'lg'}
                  kind="primary"
                  className={pick(classes, 'done')}
                  data-quiet={areLinksQuiet || undefined}
                  onClick={here.onDone}
                >
                  Done
                </Button>
              )}
            </>
          ) : null}
        </Group>
      </Group>
      {/* Every link as it would be drawn, never seen: what the links' widths are read from. */}
      <Box ref={measureReference} aria-hidden inert className={pick(classes, 'measure')}>
        {items.map((item) => (
          <Box key={item.to} className={pick(classes, 'item')}>
            <LinkFace item={item} isQuiet={false} />
          </Box>
        ))}
        <Box className={pick(classes, 'item')}>{moreFace}</Box>
        {items.map((item) => (
          <Box key={item.to} className={pick(classes, 'item')}>
            <LinkFace item={item} isQuiet />
          </Box>
        ))}
      </Box>
    </Panel>
  );
}
