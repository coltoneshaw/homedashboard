import { IconPhotoOff, IconPlugConnected } from '@tabler/icons-react';
import type { CSSProperties } from 'react';
import { Button, Icon, Panel, pick, Text, Title } from '@/shared/ds';
import { useNow } from '../useNow';
import classes from './IdleScreen.module.css';
import { IdleSlot } from './IdleSlot';
import { slots } from './collage';
import type { Pace, Photo } from './collage';
import { cornerAt } from './corner';
import { useCollage } from './useCollage';

/**
What the wall has to show: photos in the slots, or a card saying why not.
*/
export type IdleAlbum =
  | { kind: 'photos'; photos: readonly Photo[]; pace: Pace }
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
  onWake: () => void;
  onConnect: () => void;
}

const hint = 'Touch anywhere to open the wall';

function Collage({ photos, pace }: { photos: readonly Photo[]; pace: Pace }) {
  const { collage, fail } = useCollage(photos, pace);
  const now = useNow();
  const row = (from: number, to: number) =>
    slots
      .slice(from, to)
      .map((slot) => (
        <IdleSlot key={slot.id} slot={slot} photo={collage.shown[slot.id]} onFail={fail} />
      ));
  return (
    <>
      <div className={`${pick(classes, 'row')} ${pick(classes, 'top')}`}>{row(0, 3)}</div>
      <div className={`${pick(classes, 'row')} ${pick(classes, 'bottom')}`}>{row(3, 8)}</div>
      <Panel
        kind="glass"
        className={`${pick(classes, 'clock')} ${pick(classes, `corner-${cornerAt(now.minutes)}`)}`}
        radius="lg"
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
fixed places, with the clock in a dark glass card; or, with no photos to
show, the clock big and a card saying why. It takes any touch or key as
"open the wall" and does nothing else with it.
*/
export function IdleScreen({ album, canConnect, onWake, onConnect }: IdleScreenProperties) {
  const isPlain = album.kind !== 'photos';
  const style =
    album.kind === 'photos'
      ? ({ '--idle-fade': `${String(album.pace.fadeSeconds)}s` } as CSSProperties)
      : undefined;
  return (
    <section
      aria-label="Idle wall"
      className={
        isPlain ? `${pick(classes, 'screen')} ${pick(classes, 'plain')}` : pick(classes, 'screen')
      }
      style={style}
    >
      {album.kind === 'photos' ? (
        <Collage photos={album.photos} pace={album.pace} />
      ) : (
        <NoPhotos album={album} canConnect={canConnect} onConnect={onConnect} />
      )}
      <button
        type="button"
        className={pick(classes, 'wake')}
        aria-label="Open the wall"
        onClick={onWake}
      />
    </section>
  );
}
