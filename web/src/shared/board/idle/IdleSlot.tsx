import { useState } from 'react';
import { pick } from '@/shared/ds';
import classes from './IdleScreen.module.css';
import type { Photo, Slot } from './collage';

interface Layers {
  now: Photo | undefined;
  before: Photo | undefined;
}

/**
The size of the picture a slot asks the server for: the big one is large,
the small squares and talls are small, the wide ones in between.
*/
function sizeFor(slot: Slot) {
  if (slot.isBig) return 'large';
  return slot.shape === 'wide' ? 'medium' : 'small';
}

/**
One place on the idle wall. Its box is fixed, so a photo that is slow to
arrive moves nothing; the photo's own color fills it until the picture is in.
A new photo fades in over the one it replaces, which stays underneath until
the next change.
*/
export function IdleSlot({
  slot,
  photo,
  onFail,
}: {
  slot: Slot;
  photo: Photo | undefined;
  onFail: (id: string) => void;
}) {
  const [layers, setLayers] = useState<Layers>({ now: photo, before: undefined });
  if (layers.now?.id !== photo?.id) {
    setLayers({ now: photo, before: layers.now });
  }
  const [broken, setBroken] = useState<string>();
  const size = sizeFor(slot);
  const isBroken = layers.now !== undefined && broken === layers.now.id;
  return (
    <div
      className={pick(classes, 'slot')}
      data-slot={slot.id}
      data-shape={slot.shape}
      style={{ background: layers.now?.color }}
    >
      {!isBroken && layers.before ? (
        <img
          key={layers.before.id}
          className={pick(classes, 'before')}
          src={`${layers.before.url}?size=${size}`}
          alt=""
        />
      ) : null}
      {!isBroken && layers.now ? (
        <img
          key={layers.now.id}
          className={pick(classes, 'photo')}
          src={`${layers.now.url}?size=${size}`}
          alt=""
          ref={(image) => {
            if (image?.complete) image.dataset['ready'] = 'yes';
          }}
          onError={() => {
            setBroken(layers.now?.id);
            onFail(layers.now?.id ?? '');
          }}
          onLoad={(event) => {
            event.currentTarget.dataset['ready'] = 'yes';
          }}
        />
      ) : null}
    </div>
  );
}
