import { useEffect, useState } from 'react';
import { advance, deal, skip } from './collage';
import type { Pace, Photo } from './collage';

/**
The eight slots of the idle wall and what is in them. One slot changes every
`slotSeconds`, the big one every `bigSlotMinutes`, and a photo is not shown
again until the others of its shape have been. A new album (a different set
of photos) is dealt again from the start. `fail` is for a picture that did
not load: the slot moves on to the next photo.
*/
export function useCollage(photos: readonly Photo[], pace: Pace) {
  const key = photos.map((photo) => photo.id).join(',');
  const [collage, setCollage] = useState(() => deal(photos, pace.shuffle ? Math.random : () => 0));
  const [dealtFor, setDealtFor] = useState(key);
  if (dealtFor !== key) {
    setDealtFor(key);
    setCollage(deal(photos, pace.shuffle ? Math.random : () => 0));
  }
  useEffect(() => {
    if (photos.length === 0) return;
    const timer = setInterval(() => {
      setCollage((held) => advance(held, photos, pace));
    }, pace.slotSeconds * 1000);
    return () => {
      clearInterval(timer);
    };
  }, [photos, pace]);
  const fail = (id: string) => {
    setCollage((held) => skip(held, photos, id));
  };
  return { collage, fail };
}
