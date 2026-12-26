import { IconPhotoOff, IconPlugConnected } from '@tabler/icons-react';
import { useReducedMotion } from '@mantine/hooks';
import { useEffect, useEffectEvent, useState, useSyncExternalStore } from 'react';
import type { CSSProperties } from 'react';
import { Button, Icon, Panel, pick, Text, Title } from '@/shared/ds';
import { StaleChip } from '../StaleChip';
import { useNow } from '../useNow';
import classes from './IdleScreen.module.css';
import { IdleSlot } from './IdleSlot';
import type { StandIn } from './IdleSlot';
import { slots } from './collage';
import type { Pace, Photo } from './collage';
import { cornerAt } from './corner';
import { dimOpacity, motion } from './motion';
import { createPictures, sourceOf } from './pictures';
import type { Pictures } from './pictures';
import { useCollage } from './useCollage';

/**
What the wall has to show: photos in the slots, or a card saying why not.
*/
export type IdleAlbum =
  | {
      kind: 'photos';
      photos: readonly Photo[];
      pace: Pace;
      /**
      The brightness the photos and the clock play at: 100 is full, 10 the
      darkest.
      */
      dimPercent: number;
    }
  | { kind: 'empty'; album: string }
  | { kind: 'none' }
  | { kind: 'loading' }
  /**
  Only the clock, on the screen's own dark ground, ready at once: while nobody's album may be shown
  (a person is being signed out under it) and until the wall's own album has come.
  */
  | { kind: 'clock' };

interface IdleScreenProperties {
  album: IdleAlbum;
  /**
  Whether the server says the person at the wall is a parent: the only one
  who is offered Connect.
  */
  canConnect: boolean;
  /**
  The wall is waking: the collage lifts away and nothing in it takes a touch.
  */
  isLeaving?: boolean;
  /**
  Told once, when the screen first shows: its first pictures are ready, or
  the wait for them ran out.
  */
  onReveal?: () => void;
  /**
  Shows at once, ready or not, and takes no wake: a sign-out the server has
  not confirmed yet is behind it.
  */
  isHeld?: boolean;
  /**
  The dark ground is drawn at once, before the screen is ready: what is under it is a page that
  signed out and is empty. The clock comes in on it.
  */
  isGroundUp?: boolean;
  /**
  One short line over the photos: why a touch did not wake the wall.
  */
  notice?: string;
  /**
  The line under the clock that says what a touch does.
  */
  hint?: string;
  /**
  Drawn as the page itself, under dialogs, rather than over the wall. The away
  screen has no wall beneath it, and its PIN pad must show above the clock.
  */
  isPage?: boolean;
  onWake: () => void;
  onConnect: () => void;
}

const wakeHint = 'Touch anywhere to open the wall';

/**
True for the first second the collage shows, while the slots deal in: from
the moment it is revealed, not while it waits unseen.
*/
function useIsDealing(isCalm: boolean, isRevealed: boolean) {
  const [phase, setPhase] = useState<'waiting' | 'dealing' | 'dealt'>(isCalm ? 'dealt' : 'waiting');
  if (phase === 'waiting' && isRevealed) setPhase('dealing');
  useEffect(() => {
    if (phase !== 'dealing') return;
    const timer = setTimeout(
      () => {
        setPhase('dealt');
      },
      slots.length * motion.dealStaggerMs + motion.dealMs,
    );
    return () => {
      clearTimeout(timer);
    };
  }, [phase]);
  return phase === 'dealing';
}

function Collage({
  photos,
  pace,
  dimPercent,
  isRunning,
  isRevealed,
  pictures,
  onReady,
}: {
  photos: readonly Photo[];
  pace: Pace;
  dimPercent: number;
  isRunning: boolean;
  isRevealed: boolean;
  pictures: Pictures;
  onReady: () => void;
}) {
  const isCalm = useReducedMotion();
  const { collage, moves, fail } = useCollage(photos, pace, {
    isCalm,
    isRunning: isRunning && isRevealed,
  });
  const isDealing = useIsDealing(isCalm, isRevealed);
  const now = useNow();
  const { layout } = collage;
  useSyncExternalStore(pictures.subscribe, pictures.version);
  // Each slot's own picture, and whether it is ready to draw.
  const wanted = layout.slots.map((slot) => {
    const photo = collage.shown[slot.id];
    const source = photo ? sourceOf(photo, slot) : undefined;
    return {
      slot,
      photo,
      source,
      isReady: source !== undefined && pictures.stateOf(source) === 'ready',
    };
  });
  const isReady = wanted.every((each) => each.photo === undefined || each.isReady);
  const tellReady = useEffectEvent(onReady);
  useEffect(() => {
    if (isReady) tellReady();
  }, [isReady]);
  // Only what the wall shows now is kept: a photo that comes round again is
  // made ready afresh.
  const sources = wanted
    .map((each) => each.source)
    .filter((source) => source !== undefined)
    .join('\n');
  useEffect(() => {
    pictures.keep(sources.split('\n'));
  }, [pictures, sources]);
  // A slot with nothing ready borrows a ready picture from another slot.
  const ready = wanted.filter((each) => each.isReady);
  const standInFor = (index: number): StandIn | undefined => {
    const others = ready.filter((each) => each.slot.id !== layout.slots[index]?.id);
    const lent = others[index % Math.max(others.length, 1)];
    return lent?.photo && lent.source ? { photo: lent.photo, source: lent.source } : undefined;
  };
  const row = (from: number, to: number) =>
    layout.slots
      .slice(from, to)
      .map((slot, index) => (
        <IdleSlot
          key={slot.id}
          slot={slot}
          photo={collage.shown[slot.id]}
          move={moves[slot.id]}
          pace={pace}
          isCalm={isCalm}
          deal={isDealing ? from + index : undefined}
          pictures={pictures}
          standIn={standInFor(from + index)}
          onFail={fail}
        />
      ));
  const dim = dimOpacity(dimPercent);
  return (
    <>
      {layout.name === 'full' ? (
        <>
          <div className={`${pick(classes, 'row')} ${pick(classes, 'top')}`}>{row(0, 3)}</div>
          <div className={`${pick(classes, 'row')} ${pick(classes, 'bottom')}`}>{row(3, 8)}</div>
        </>
      ) : (
        <div className={`${pick(classes, 'row')} ${pick(classes, layout.name)}`}>
          {row(0, layout.slots.length)}
        </div>
      )}
      <Panel
        kind="glass"
        className={`${pick(classes, 'clock')} ${pick(classes, `corner-${cornerAt(now.minutes)}`)}`}
        radius="lg"
        style={{ '--clock-glide': `${String(motion.clockGlideMs)}ms` }}
      >
        <Text className={pick(classes, 'time')} component="div">
          {now.time}
        </Text>
        <Text className={pick(classes, 'date')} component="div">
          {now.date}
        </Text>
      </Panel>
      <div className={pick(classes, 'stale')}>
        <StaleChip />
      </div>
      <Panel kind="glass" className={pick(classes, 'hint')}>
        {wakeHint}
      </Panel>
      {dim > 0 ? (
        <div className={pick(classes, 'dim')} data-dim={dim} style={{ opacity: dim }} />
      ) : null}
    </>
  );
}

function NoPhotos({
  album,
  canConnect,
  onConnect,
  hint,
}: {
  album: Exclude<IdleAlbum, { kind: 'photos' }>;
  canConnect: boolean;
  onConnect: () => void;
  hint: string;
}) {
  const now = useNow();
  const isEmpty = album.kind === 'empty';
  return (
    <>
      <div className={pick(classes, 'bigClock')}>
        <Text className={pick(classes, 'bigTime')} component="div">
          {now.time}
        </Text>
        <Text className={pick(classes, 'bigDate')} component="div" tone="quiet">
          {now.date}
        </Text>
      </div>
      {album.kind === 'loading' || album.kind === 'clock' ? null : (
        <Panel className={pick(classes, 'card')}>
          <Icon of={isEmpty ? IconPhotoOff : IconPlugConnected} />
          <Title order={2} className={pick(classes, 'cardTitle')}>
            {isEmpty ? 'The photo album is empty' : 'No photo album yet'}
          </Title>
          <Text className={pick(classes, 'cardText')}>
            {isEmpty
              ? `Add photos to the “${album.album}” album in Immich. They show here within the hour.`
              : 'A parent can connect an Immich album, and the family’s photos will show here when nobody is using the wall.'}
          </Text>
          {!isEmpty && canConnect ? (
            <Button
              className={pick(classes, 'connect')}
              leftSection={<Icon of={IconPlugConnected} />}
              onClick={onConnect}
            >
              Connect an album
            </Button>
          ) : null}
        </Panel>
      )}
      <div className={pick(classes, 'stale')}>
        <StaleChip />
      </div>
      <Panel kind="glass" className={pick(classes, 'hint')}>
        {hint}
      </Panel>
    </>
  );
}

/**
The wall when nobody is using it: a collage of the family's photos in eight
fixed places (one, two or three large ones for an album that small), with the clock in a dark glass card; or, with no photos to
show, the clock big and a card saying why. It takes any touch or key as
"open the wall" and does nothing else with it.
*/
export function IdleScreen({
  album,
  canConnect,
  isLeaving = false,
  onReveal,
  isHeld = false,
  isGroundUp = false,
  notice,
  hint = wakeHint,
  isPage = false,
  onWake,
  onConnect,
}: IdleScreenProperties) {
  const [pictures] = useState(createPictures);
  const [isCollageReady, setIsCollageReady] = useState(false);
  const [isOver, setIsOver] = useState(false);
  const [isRevealed, setIsRevealed] = useState(false);
  // The limit runs from when the wall goes idle and the screen mounts, not
  // from the album's answer; it stops once the screen shows.
  useEffect(() => {
    if (isRevealed) return;
    const timer = setTimeout(() => {
      setIsOver(true);
    }, motion.readyLimitMs);
    return () => {
      clearTimeout(timer);
    };
  }, [isRevealed]);
  // The screen stays unseen, and lets every touch through to the wall, until
  // what it shows is ready: the album's list, and the first picture of
  // every slot. Past the limit it shows what it has.
  const isReady = album.kind === 'photos' ? isCollageReady : album.kind !== 'loading';
  if (!isRevealed && (isReady || isOver || isHeld)) setIsRevealed(true);
  const reveal = useEffectEvent(() => onReveal?.());
  useEffect(() => {
    if (isRevealed) reveal();
  }, [isRevealed]);
  const markReady = () => {
    setIsCollageReady(true);
  };
  const names = [pick(classes, 'screen')];
  if (album.kind !== 'photos') names.push(pick(classes, 'plain'));
  if (album.kind === 'clock' || album.kind === 'loading') names.push(pick(classes, 'night'));
  if (!isRevealed) names.push(pick(classes, isGroundUp ? 'ground' : 'waiting'));
  if (isLeaving) names.push(pick(classes, 'leaving'));
  if (isPage) names.push(pick(classes, 'page'));
  const style = {
    '--wake-ms': `${String(motion.wakeMs)}ms`,
    '--load-fade': `${String(motion.loadFadeMs)}ms`,
  } as CSSProperties;
  return (
    <section
      aria-label="Idle wall"
      aria-hidden={isLeaving || !isRevealed || undefined}
      data-ground={isGroundUp && !isRevealed ? 'night' : undefined}
      className={names.join(' ')}
      style={style}
    >
      {album.kind === 'photos' ? (
        <Collage
          photos={album.photos}
          pace={album.pace}
          dimPercent={album.dimPercent}
          isRunning={!isLeaving}
          isRevealed={isRevealed}
          pictures={pictures}
          onReady={markReady}
        />
      ) : (
        <NoPhotos album={album} canConnect={canConnect} onConnect={onConnect} hint={hint} />
      )}
      {notice ? (
        <Panel kind="glass" className={pick(classes, 'notice')} role="status">
          {notice}
        </Panel>
      ) : null}
      <button
        type="button"
        className={pick(classes, 'wake')}
        aria-label="Open the wall"
        tabIndex={isLeaving || !isRevealed ? -1 : undefined}
        onClick={onWake}
      />
    </section>
  );
}
