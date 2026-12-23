import { IconPhotoOff, IconPlugConnected } from '@tabler/icons-react';
import { useReducedMotion } from '@mantine/hooks';
import { useEffect, useState } from 'react';
import type { CSSProperties } from 'react';
import { Button, Icon, Panel, pick, Text, Title } from '@/shared/ds';
import { useNow } from '../useNow';
import classes from './IdleScreen.module.css';
import { IdleSlot } from './IdleSlot';
import { slots } from './collage';
import type { Pace, Photo } from './collage';
import { cornerAt } from './corner';
import { dimOpacity, motion } from './motion';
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
  | { kind: 'loading' };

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
  onWake: () => void;
  onConnect: () => void;
}

const hint = 'Touch anywhere to open the wall';

/**
True for the first second the collage shows, while the slots deal in.
*/
function useIsDealing(isCalm: boolean) {
  const [isDealing, setIsDealing] = useState(!isCalm);
  useEffect(() => {
    if (!isDealing) return;
    const timer = setTimeout(
      () => {
        setIsDealing(false);
      },
      slots.length * motion.dealStaggerMs + motion.dealMs,
    );
    return () => {
      clearTimeout(timer);
    };
  }, [isDealing]);
  return isDealing;
}

function Collage({
  photos,
  pace,
  dimPercent,
  isRunning,
}: {
  photos: readonly Photo[];
  pace: Pace;
  dimPercent: number;
  isRunning: boolean;
}) {
  const isCalm = useReducedMotion();
  const { collage, moves, fail } = useCollage(photos, pace, { isCalm, isRunning });
  const isDealing = useIsDealing(isCalm);
  const now = useNow();
  const { layout } = collage;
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
      <Panel kind="glass" className={pick(classes, 'hint')}>
        {hint}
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
}: {
  album: Exclude<IdleAlbum, { kind: 'photos' }>;
  canConnect: boolean;
  onConnect: () => void;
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
      {album.kind === 'loading' ? null : (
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
  onWake,
  onConnect,
}: IdleScreenProperties) {
  const names = [pick(classes, 'screen')];
  if (album.kind !== 'photos') names.push(pick(classes, 'plain'));
  if (isLeaving) names.push(pick(classes, 'leaving'));
  const style = {
    '--wake-ms': `${String(motion.wakeMs)}ms`,
    '--load-fade': `${String(motion.loadFadeMs)}ms`,
  } as CSSProperties;
  return (
    <section
      aria-label="Idle wall"
      aria-hidden={isLeaving || undefined}
      className={names.join(' ')}
      style={style}
    >
      {album.kind === 'photos' ? (
        <Collage
          photos={album.photos}
          pace={album.pace}
          dimPercent={album.dimPercent}
          isRunning={!isLeaving}
        />
      ) : (
        <NoPhotos album={album} canConnect={canConnect} onConnect={onConnect} />
      )}
      <button
        type="button"
        className={pick(classes, 'wake')}
        aria-label="Open the wall"
        tabIndex={isLeaving ? -1 : undefined}
        onClick={onWake}
      />
    </section>
  );
}
