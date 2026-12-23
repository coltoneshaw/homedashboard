import { useEffect, useState } from 'react';
import type { CSSProperties } from 'react';
import { pick } from '@/shared/ds';
import classes from './IdleScreen.module.css';
import { cropFor } from './collage';
import type { Pace, Photo, Slot } from './collage';
import { driftFor, motion, moveMs } from './motion';
import type { Move } from './motion';

interface Layers {
  now: Photo | undefined;
  /**
  The photo going away while a change plays; gone when it is done.
  */
  before: Photo | undefined;
  move: Move | undefined;
}

/**
The size of the picture a slot asks the server for: the big one is large,
the small squares and talls are small, the wide ones in between.
*/
function sizeFor(slot: Slot) {
  if (slot.isBig) return 'large';
  return slot.shape === 'wide' ? 'medium' : 'small';
}

function sourceOf(photo: Photo, slot: Slot) {
  return `${photo.url}?size=${sizeFor(slot)}`;
}

/**
Resolves once the picture is decoded and ready to draw, so a change never
turns over to a blank back. A browser that cannot say resolves at once.
*/
async function decoded(source: string) {
  const image = new Image();
  image.src = source;
  if (typeof image.decode !== 'function') return;
  await image.decode();
}

const fade: Move = { kind: 'fade', direction: 'left', delayMs: 0 };

/**
One place on the idle wall. Its box is fixed, so a photo that is slow to
arrive moves nothing; the photo's own color fills it until the picture is in.
A new photo is decoded first, then plays its change (a flip, a slide, a soft
zoom or a fade) over the one it replaces. While it shows it drifts slowly,
unless the screen asks for less motion.
*/
export function IdleSlot({
  slot,
  photo,
  move,
  pace,
  isCalm,
  deal,
  onFail,
}: {
  slot: Slot;
  photo: Photo | undefined;
  move: Move | undefined;
  pace: Pace;
  isCalm: boolean;
  /**
  Its place in the deal when the wall goes idle; none once dealt.
  */
  deal: number | undefined;
  onFail: (id: string) => void;
}) {
  const [layers, setLayers] = useState<Layers>({ now: photo, before: undefined, move: undefined });
  const [broken, setBroken] = useState<string>();
  // A slot whose photo goes away (the album changed under it) drops the old
  // picture at once, so nothing the album no longer has stays on the wall.
  if (!photo && layers.now) setLayers({ now: undefined, before: undefined, move: undefined });
  const nowId = layers.now?.id;

  useEffect(() => {
    if (!photo || photo.id === nowId) return;
    let isCurrent = true;
    const play = async () => {
      try {
        await decoded(sourceOf(photo, slot));
      } catch {
        if (isCurrent) onFail(photo.id);
        return;
      }
      if (!isCurrent) return;
      setLayers((held) => ({
        now: photo,
        before: held.now,
        move: isCalm ? fade : (move ?? fade),
      }));
    };
    void play();
    return () => {
      isCurrent = false;
    };
  }, [photo, nowId, slot, move, isCalm, onFail]);

  const playing = layers.before === undefined ? undefined : layers.move;
  useEffect(() => {
    if (!playing) return;
    const timer = setTimeout(
      () => {
        setLayers((held) => ({ ...held, before: undefined }));
      },
      moveMs(playing, pace) + 50,
    );
    return () => {
      clearTimeout(timer);
    };
  }, [playing, pace]);

  const isBroken = layers.now !== undefined && broken === layers.now.id;
  const shown = [
    layers.before && layers.before.id !== nowId
      ? { photo: layers.before, role: 'out' as const }
      : undefined,
    layers.now ? { photo: layers.now, role: 'in' as const } : undefined,
  ].filter((each) => each !== undefined);

  const layerClass = (role: 'in' | 'out') => {
    const names = [pick(classes, 'layer')];
    if (playing) {
      names.push(
        pick(classes, 'moving'),
        pick(classes, `${role}-${playing.kind}`),
        pick(classes, `to-${playing.direction}`),
      );
    }
    return names.join(' ');
  };
  const moveStyle = playing
    ? ({
        '--move-ms': `${String(moveMs(playing, pace) - playing.delayMs)}ms`,
        '--move-delay': `${String(playing.delayMs)}ms`,
        '--move-ease': playing.kind === 'fade' ? 'ease-in-out' : motion.kinds[playing.kind].ease,
      } as CSSProperties)
    : undefined;

  const dealStyle =
    deal === undefined
      ? undefined
      : {
          '--deal-delay': `${String(deal * motion.dealStaggerMs)}ms`,
          '--deal-ms': `${String(motion.dealMs)}ms`,
        };

  return (
    <div
      className={
        deal === undefined
          ? pick(classes, 'slot')
          : `${pick(classes, 'slot')} ${pick(classes, 'dealing')}`
      }
      data-slot={slot.id}
      data-shape={slot.shape}
      data-move={playing?.kind}
      style={{
        // While a change plays the slot's backdrop is the wall's dark, never
        // the next photo's color, so nothing bright flashes behind it.
        background: playing ? undefined : layers.now?.color,
        ...dealStyle,
      }}
    >
      {isBroken
        ? null
        : shown.map(({ photo: each, role }) => {
            const drift = driftFor(each.id, slot.isBig === true, pace);
            return (
              <div key={each.id} className={layerClass(role)} data-layer={role} style={moveStyle}>
                <img
                  className={
                    isCalm
                      ? pick(classes, 'photo')
                      : `${pick(classes, 'photo')} ${pick(classes, 'drift')}`
                  }
                  src={sourceOf(each, slot)}
                  alt=""
                  data-ready={layers.move ? 'yes' : undefined}
                  style={
                    isCalm
                      ? { objectPosition: cropFor(each, slot) }
                      : ({
                          objectPosition: cropFor(each, slot),
                          '--drift-ms': `${String(drift.ms)}ms`,
                          '--drift-steps': String(drift.steps),
                          '--drift-scale': String(drift.scale),
                          '--drift-x': `${String(drift.x * 100)}%`,
                          '--drift-y': `${String(drift.y * 100)}%`,
                        } as CSSProperties)
                  }
                  ref={(image) => {
                    if (image?.complete) image.dataset['ready'] = 'yes';
                  }}
                  onError={() => {
                    if (role !== 'in') return;
                    setBroken(each.id);
                    onFail(each.id);
                  }}
                  onLoad={(event) => {
                    event.currentTarget.dataset['ready'] = 'yes';
                  }}
                />
              </div>
            );
          })}
    </div>
  );
}
