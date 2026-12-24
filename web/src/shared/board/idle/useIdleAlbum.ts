import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { IdlePhotos } from '@/lib/wire';
import type { Photo } from './collage';
import type { IdleAlbum } from './IdleScreen';

const HOUR = 3_600_000;

function isFraction(value: unknown): value is number {
  return typeof value === 'number' && value >= 0 && value <= 1;
}

/**
Where the server says the picture's face is, as fractions of its own width and
height from the top left: both or neither, each from 0 to 1. Anything else is
no focus, and the crop stays in the middle. The fields are not in the wire
types until the server sends them, so they are read for what they are.
*/
function focusOf(photo: object): Photo['focus'] {
  if (!('focusX' in photo) || !('focusY' in photo)) return undefined;
  const { focusX: x, focusY: y } = photo;
  return isFraction(x) && isFraction(y) ? { x, y } : undefined;
}

/**
What the wall draws from what the server sent: the photos (the sample set
or the album's), a card for an empty album, or the card for no album.
*/
function albumOf(answer: IdlePhotos): IdleAlbum {
  if (answer.state === 'empty') return { kind: 'empty', album: answer.settings.album };
  if (answer.state === 'notFound' || answer.photos.length === 0) return { kind: 'none' };
  return {
    kind: 'photos',
    photos: answer.photos.map((photo) => {
      const focus = focusOf(photo);
      return {
        id: photo.id,
        shape: photo.shape,
        url: photo.url,
        color: photo.color,
        ...(focus && { focus }),
      };
    }),
    pace: {
      slotSeconds: answer.settings.slotSeconds,
      bigSlotMinutes: answer.settings.bigSlotMinutes,
      fadeSeconds: answer.settings.fadeSeconds,
      shuffle: answer.settings.shuffle,
    },
    dimPercent: answer.settings.dimPercent,
  };
}

/**
The album the idle wall shows, from the server. This is the one place the
photos are fetched. The list is read when the wall goes idle and again each
hour while it stays so, and whenever the server says the album changed.
*/
export function useIdleAlbum(isIdle: boolean): IdleAlbum {
  const query = useQuery({
    queryKey: qk.idle.list(),
    queryFn: () => api('GET /idle/photos'),
    enabled: isIdle,
    staleTime: HOUR / 12,
    refetchInterval: HOUR,
    select: albumOf,
  });
  return query.data ?? { kind: 'loading' };
}
