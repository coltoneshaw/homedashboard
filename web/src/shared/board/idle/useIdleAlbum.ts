import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { IdlePhoto, IdlePhotos } from '@/lib/wire';
import type { Photo } from './collage';
import type { IdleAlbum } from './IdleScreen';

const HOUR = 3_600_000;

/**
Where the server says the picture's face is, as fractions of its own width and
height from the top left: both or neither, each from 0 to 1. Without it the
crop stays in the middle.
*/
function focusOf({ focusX: x, focusY: y }: IdlePhoto): Photo['focus'] {
  return x === undefined || y === undefined ? undefined : { x, y };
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
hour while it stays so, and whenever the server says the album changed. `isHeldBack`: a person is
signed in on this wall or being signed out, and what the server sent them (a parent may have hidden
the album from the wall) is never drawn; it is not asked for either, until the wall is nobody's.
*/
export function useIdleAlbum(isIdle: boolean, isHeldBack = false): IdleAlbum {
  const query = useQuery({
    queryKey: qk.idle.list(),
    queryFn: () => api('GET /idle/photos'),
    enabled: isIdle && !isHeldBack,
    staleTime: HOUR / 12,
    refetchInterval: HOUR,
    select: albumOf,
  });
  // While a person is signed in or being signed out, nothing of theirs is drawn: the clock.
  if (isHeldBack) return { kind: 'clock' };
  return query.data ?? { kind: 'loading' };
}
