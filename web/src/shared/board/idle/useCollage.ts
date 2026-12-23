import { useDocumentVisibility } from '@mantine/hooks';
import { useEffect, useState } from 'react';
import { deal, isTurning, randomFor, skip } from './collage';
import type { Pace, Photo } from './collage';
import { start, step } from './motion';

/**
The slots of the idle wall, what is in them and how each last changed.
One slot changes every `slotSeconds`, the big one every `bigSlotMinutes`, a
photo is not shown again until every other photo has been, and every
so often a wave turns a few over at once. A new album (a different set of
photos) is dealt again from the start. `fail` is for a picture that did not
load: the slot moves on to the next photo. One to three photos each keep
their place. Nothing changes while `isRunning`
is off (the wall is waking) or while the tab is hidden.
*/
export function useCollage(
  photos: readonly Photo[],
  pace: Pace,
  { isCalm, isRunning }: { isCalm: boolean; isRunning: boolean },
) {
  const key = photos.map((photo) => photo.id).join(',');
  const dealt = () => start(deal(photos, randomFor(pace)));
  const [show, setShow] = useState(dealt);
  const [dealtFor, setDealtFor] = useState(key);
  if (dealtFor !== key) {
    setDealtFor(key);
    setShow(dealt());
  }
  const isShown = useDocumentVisibility() === 'visible';
  const isChanging = isTurning(show.collage);
  useEffect(() => {
    if (!isRunning || !isShown || !isChanging) return;
    const timer = setInterval(() => {
      setShow((held) => step(held, photos, pace, { isCalm, random: Math.random }));
    }, pace.slotSeconds * 1000);
    return () => {
      clearInterval(timer);
    };
  }, [photos, pace, isCalm, isRunning, isShown, isChanging]);
  const fail = (id: string) => {
    setShow((held) => ({ ...held, collage: skip(held.collage, photos, id) }));
  };
  return { collage: show.collage, moves: show.moves, fail };
}
