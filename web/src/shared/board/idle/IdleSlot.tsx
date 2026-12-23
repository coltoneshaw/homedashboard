import { useEffect, useState } from 'react';
import type { CSSProperties } from 'react';
import { pick } from '@/shared/ds';
import classes from './IdleScreen.module.css';
import { cropFor } from './collage';
import type { Pace, Photo, Slot } from './collage';
import { driftFor, motion, moveMs } from './motion';
import type { Move } from './motion';
import { sourceOf } from './pictures';
import type { Pictures } from './pictures';

interface Layers {
  now: Photo | undefined;
  /**
  The photo going away while a change plays; gone when it is done.
  */
  before: Photo | undefined;
  move: Move | undefined;
}

/**
A ready picture another slot has, drawn in a slot whose own is not ready yet.
*/
export interface StandIn {
  photo: Photo;
  source: string;
}

const fade: Move = { kind: 'fade', direction: 'left', delayMs: 0 };

/**
One place on the idle wall. Its box is fixed, so a photo that is slow to
arrive moves nothing. A slot only ever draws a picture that is loaded and
decoded: until its first one is, it draws another slot's ready picture
(`standIn`). A new photo is made ready off screen first, then plays its change (a flip, a slide, a soft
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
  pictures,
  standIn,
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
  pictures: Pictures;
  standIn: StandIn | undefined;
  onFail: (id: string) => void;
}) {
  const [layers, setLayers] = useState<Layers>(() => ({
    now: photo && pictures.stateOf(sourceOf(photo, slot)) === 'ready' ? photo : undefined,
    before: undefined,
    move: undefined,
  }));
  const [broken, setBroken] = useState<string>();
  // A slot whose photo goes away (the album changed under it) drops the old
  // picture at once, so nothing the album no longer has stays on the wall.
  if (!photo && layers.now) setLayers({ now: undefined, before: undefined, move: undefined });
  const nowId = layers.now?.id;

  useEffect(() => {
    if (!photo || photo.id === nowId) return;
    let isCurrent = true;
    const play = async () => {
      const isReady = await pictures.load(sourceOf(photo, slot));
      if (!isCurrent) return;
      if (!isReady) {
        onFail(photo.id);
        return;
      }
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
  }, [photo, nowId, slot, move, isCalm, pictures, onFail]);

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
  const stood = layers.now === undefined ? standIn : undefined;
  const shown = [
    layers.before && layers.before.id !== nowId
      ? { photo: layers.before, role: 'out' as const, source: sourceOf(layers.before, slot) }
      : undefined,
    layers.now
      ? { photo: layers.now, role: 'in' as const, source: sourceOf(layers.now, slot) }
      : undefined,
    stood ? { photo: stood.photo, role: 'in' as const, source: stood.source } : undefined,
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
      data-stand-in={stood ? 'yes' : undefined}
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
        : shown.map(({ photo: each, role, source }) => {
            const drift = driftFor(each.id, slot.isBig === true, pace);
            return (
              <div key={each.id} className={layerClass(role)} data-layer={role} style={moveStyle}>
                <img
                  className={
                    isCalm
                      ? pick(classes, 'photo')
                      : `${pick(classes, 'photo')} ${pick(classes, 'drift')}`
                  }
                  src={source}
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
