import { useEffect, useState } from 'react';
import { advance, deal } from './collage';
import type { Collage, Pace, Photo } from './collage';

/**
The eight slots of the idle wall and what is in them. One slot changes every
ten seconds, the big one every five minutes, and a photo is not shown again
until the others of its shape have been. A new album (a different set of
photos) is dealt again from the start.
*/
export function useCollage(photos: readonly Photo[], pace: Pace): Collage {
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
  return collage;
}
