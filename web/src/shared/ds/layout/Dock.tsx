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
import { IconMicrophone, IconUser, IconUsers, IconVolume } from '@tabler/icons-react';
import { useEffect, useLayoutEffect, useRef, useState } from 'react';
import type { ReactNode } from 'react';
import { Link } from 'react-router';
import { Icon } from '../base/Icon';
import type { IconPicture } from '../base/Icon';
import { Button } from '../base/Button';
import { IconButton } from '../base/IconButton';
import { Panel } from '../base/Panel';
import { Text } from '../base/Text';
import { pick } from '../internal/pick';
import { PersonAvatar } from '../people/PersonAvatar';
import { useIsArranging } from './arranging';
import classes from './Dock.module.css';
import { DOCK_LAST_STEP, DOCK_STEPS, areFacesTouching, fitLinks } from './dockFit';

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
}

interface DockPerson {
  id: number;
  name: string;
  color: string;
  left: number;
}

/**
Where each person's page is on a screen, for Pages and My page, and whose
page is being shown.
*/
export interface DockFaces {
  href: (id: number) => string;
  /**
  What a link to someone's page is called: "Fi's goals".
  */
  label: (name: string) => string;
  /**
  Whose page this screen is showing, marked in Pages.
  */
  activeId?: number;
}

/**
Who is here on this screen, and what a tap on a face and Done do. The shell
fills it from the session; the dock only draws it.
*/
export interface DockHere {
  /**
  Who is signed in on this screen. Their face is ringed.
  */
  personId?: number;
  /**
  The kid a parent who is here is acting for: their face is ringed, the
  parent's keeps a small mark, and the dock reads "Alex for Finn".
  */
  actingForId?: number;
  /**
  A face was tapped: "this is me".
  */
  onFace: (id: number) => void;
  /**
  Done was tapped: being here ends.
  */
  onDone: () => void;
}

const meDefault: DockFaces = {
  href: (id) => `/me/${String(id)}`,
  label: (name) => `${name}'s day`,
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
  people: readonly DockPerson[];
  isReading: boolean;
  onToggleReading: () => void;
  onTalk: () => void;
  /**
  Where Pages and My page lead on this screen. Left out, each person's own
  dashboard. A screen that can show itself for one person (Goals) points
  them at that instead.
  */
  faces?: DockFaces;
  /**
  Who is here. Left out, nobody, and a face does nothing.
  */
  here?: DockHere;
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

A face is a button that says "this is me" and never goes anywhere. Pages
lists everyone's page and changes nobody; My page and Done are there only
while someone is here.

It is one row at every width and is never wider than the box it is in. It
measures itself: the page links that do not fit go under Pages, and the
controls fold in the order `DOCK_STEPS` gives, so every screen stays one tap
or two away.
*/
export function Dock({
  active,
  items,
  people,
  isReading,
  onToggleReading,
  onTalk,
  faces = meDefault,
  here,
}: DockProperties) {
  // While a board is arranged the dock goes quiet: its page links stay, My page and Done go.
  const isArranging = useIsArranging();
  const nameOf = (id: number | undefined) => people.find((person) => person.id === id)?.name;
  const hereName = nameOf(here?.personId);
  const forName = nameOf(here?.actingForId);
  const forId = forName === undefined ? here?.personId : here?.actingForId;
  let words = 'Tap your face';
  if (hereName !== undefined)
    words = forName === undefined ? hereName : `${hereName} for ${forName}`;

  const panelReference = useRef<HTMLDivElement>(null);
  const rowReference = useRef<HTMLDivElement>(null);
  const controlsReference = useRef<HTMLDivElement>(null);
  const measureReference = useRef<HTMLDivElement>(null);
  const facesReference = useRef<HTMLDivElement>(null);
  const [step, setStep] = useState(0);
  const [shown, setShown] = useState<readonly number[]>(() => items.map((_, index) => index));
  const [width, setWidth] = useState(0);
  const lastWidth = useRef(0);

  // What is in the dock changed, or what sets the width of its parts (a count's
  // badge, the name beside the faces): fold again from the start.
  const shape = [
    items.map((item) => `${item.to}:${String(item.count ?? 0)}`).join(' '),
    String(people.length),
    String(forId),
    words,
    String(isArranging),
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

  const activeIndex = items.findIndex((item) => item.to === active);
  useLayoutEffect(() => {
    const row = rowReference.current;
    const measure = measureReference.current;
    if (!row || !measure) return;
    const widths = [...measure.children].map((child) => widthOf(child));
    const room = widthOf(row) - widthOf(controlsReference.current) - gapOf(row);
    const needs = widths[Math.max(activeIndex, 0)] ?? 0;
    const next = fitLinks(widths, room, gapOf(measure), activeIndex);
    // While page links are under Pages, the controls give up their words first;
    // they shrink past that only when not even this page's link fits.
    const isCrowded = next.length < items.length && step < DOCK_STEPS.quietPages;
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
  }, [activeIndex, items.length, step, shown, width, shape]);

  const hasFolded = (of: number) => step >= of;
  const areLinksQuiet = hasFolded(DOCK_STEPS.quietLinks);
  const visible = items.filter((_, index) => shown.includes(index));
  const tucked = items.filter((_, index) => !shown.includes(index));
  const tuckedCount = tucked.reduce((total, item) => total + (item.count ?? 0), 0);
  const tuckedWords = tuckedCount > 0 ? `, ${String(tuckedCount)} to look at` : '';
  const faceSize: 'lg' | 'md' = hasFolded(DOCK_STEPS.smallerFaces) ? 'md' : 'lg';
  // Past the last room for four faces and their counts: whoever is here stays, the rest are under Who.
  const areFacesFolded = hasFolded(DOCK_STEPS.facesInWho);
  let facesGap: 'xs' | 'sm' | 'md' | 'lg' | 'xl' = 'xl';
  if (hasFolded(DOCK_STEPS.smallerFaces)) facesGap = 'lg';
  if (areFacesFolded) facesGap = 'md';
  const othersLeft = people.reduce(
    (total, person) => total + (person.id === forId ? 0 : person.left),
    0,
  );

  const faceButton = (person: DockPerson, size: 'lg' | 'md') => {
    const isFor = person.id === forId;
    const isBehind = forName !== undefined && person.id === here?.personId;
    return (
      <UnstyledButton
        key={person.id}
        aria-label={person.name}
        aria-pressed={isFor}
        data-behind={isBehind || undefined}
        data-size={size}
        data-folded={areFacesFolded || undefined}
        className={pick(classes, 'face')}
        onClick={() => {
          here?.onFace(person.id);
        }}
      >
        <PersonAvatar name={person.name} color={person.color} size={size} left={person.left} />
      </UnstyledButton>
    );
  };

  const talk = hasFolded(DOCK_STEPS.quietVoice) ? (
    <IconButton
      size="input-lg"
      kind="quiet"
      label="Talk to me"
      icon={IconMicrophone}
      onClick={onTalk}
    />
  ) : (
    <Button size="lg" kind="family" leftSection={<Icon of={IconMicrophone} />} onClick={onTalk}>
      Talk to me
    </Button>
  );
  const read = hasFolded(DOCK_STEPS.quietVoice) ? (
    <IconButton
      size="input-lg"
      kind={isReading ? 'primary' : 'quiet'}
      label="Read to me"
      icon={IconVolume}
      aria-pressed={isReading}
      onClick={onToggleReading}
    />
  ) : (
    <Button
      size="lg"
      kind={isReading ? 'primary' : 'quiet'}
      leftSection={<Icon of={IconVolume} />}
      aria-pressed={isReading}
      onClick={onToggleReading}
    >
      Read to me
    </Button>
  );
  const pagesButton = hasFolded(DOCK_STEPS.quietPages) ? (
    <IconButton size="input-lg" kind="quiet" label={`Pages${tuckedWords}`} icon={IconUsers} />
  ) : (
    <Button size="lg" kind="quiet" leftSection={<Icon of={IconUsers} />}>
      Pages
      {tuckedCount > 0 ? <VisuallyHidden>{tuckedWords}</VisuallyHidden> : null}
    </Button>
  );
  const myPage = forId === undefined || here === undefined ? null : faces.href(forId);

  const menu: ReactNode[] = [];
  if (tucked.length > 0)
    menu.push(
      <Stack gap="xs" key="links">
        {tucked.map((item) => (
          <Button
            key={item.to}
            kind="bare"
            size="md"
            justify="start"
            component={Link}
            to={item.to}
            leftSection={<Icon of={item.icon} />}
            aria-current={item.to === active ? 'page' : undefined}
            {...((item.count ?? 0) > 0 && {
              rightSection: (
                <Text size="sm" kind="strong">
                  {String(item.count)}
                </Text>
              ),
            })}
          >
            {item.label}
          </Button>
        ))}
      </Stack>,
    );
  if (hasFolded(DOCK_STEPS.voiceInPages))
    menu.push(
      <Stack gap="xs" key="voice">
        <Button
          kind="family"
          size="md"
          justify="start"
          leftSection={<Icon of={IconMicrophone} />}
          onClick={onTalk}
        >
          Talk to me
        </Button>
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
      </Stack>,
    );

  return (
    <Panel
      ref={panelReference}
      component="nav"
      aria-label="Screens"
      p="sm"
      radius="xl"
      className={pick(classes, 'dock')}
      // What sits just above the dock (arranging's corner pill) finds its top by this.
      data-dock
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
          {visible.map((item) => (
            <UnstyledButton
              key={item.to}
              component={Link}
              to={item.to}
              className={pick(classes, 'item')}
              aria-current={item.to === active ? 'page' : undefined}
            >
              <LinkFace item={item} isQuiet={areLinksQuiet} />
              {(item.count ?? 0) > 0 ? (
                <VisuallyHidden>{`, ${String(item.count)} to look at`}</VisuallyHidden>
              ) : null}
            </UnstyledButton>
          ))}
        </Group>
        <Group ref={controlsReference} gap="sm" wrap="nowrap" className={pick(classes, 'controls')}>
          {hasFolded(DOCK_STEPS.voiceInPages) ? null : (
            <>
              {talk}
              {read}
            </>
          )}
          {hasFolded(DOCK_STEPS.quietVoice) ? null : (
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
            {(areFacesFolded ? people.filter((person) => person.id === forId) : people).map(
              (person) => faceButton(person, faceSize),
            )}
            {areFacesFolded ? (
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
                    {people.map((person) => faceButton(person, 'lg'))}
                  </Group>
                </Popover.Dropdown>
              </Popover>
            ) : null}
          </Group>
          <Popover position="top-end" shadow="md" withinPortal>
            <Popover.Target>
              <Indicator color="coral" size="lg" label={tuckedCount} disabled={tuckedCount <= 0}>
                {pagesButton}
              </Indicator>
            </Popover.Target>
            <Popover.Dropdown>
              <Stack gap="xs">
                {menu.flatMap((part, index) => [
                  part,
                  <Divider key={`divider-${String(index)}`} />,
                ])}
                {myPage === null || isArranging || !hasFolded(DOCK_STEPS.myPageInPages) ? null : (
                  <Button kind="soft" size="md" justify="start" component={Link} to={myPage}>
                    My page
                  </Button>
                )}
                {people.map((person) => (
                  <Button
                    key={person.id}
                    kind="bare"
                    size="md"
                    justify="start"
                    component={Link}
                    to={faces.href(person.id)}
                    aria-current={faces.activeId === person.id ? 'page' : undefined}
                  >
                    {faces.label(person.name)}
                  </Button>
                ))}
              </Stack>
            </Popover.Dropdown>
          </Popover>
          {myPage === null || here === undefined || isArranging ? null : (
            <>
              {hasFolded(DOCK_STEPS.myPageInPages) ? null : (
                <Button size="lg" kind="soft" component={Link} to={myPage}>
                  My page
                </Button>
              )}
              <Button size="lg" kind="primary" onClick={here.onDone}>
                Done
              </Button>
            </>
          )}
        </Group>
      </Group>
      {/* Every link as it would be drawn, never seen: what the links' widths are read from. */}
      <Box ref={measureReference} aria-hidden inert className={pick(classes, 'measure')}>
        {items.map((item) => (
          <Box key={item.to} className={pick(classes, 'item')}>
            <LinkFace item={item} isQuiet={areLinksQuiet} />
          </Box>
        ))}
      </Box>
    </Panel>
  );
}
