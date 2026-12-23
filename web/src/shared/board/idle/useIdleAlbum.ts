import { useQuery } from '@tanstack/react-query';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { IdlePhotos } from '@/lib/wire';
import type { IdleAlbum } from './IdleScreen';

const HOUR = 3_600_000;

/**
What the wall draws from what the server sent: the photos (the sample set
or the album's), a card for an empty album, or the card for no album.
*/
function albumOf(answer: IdlePhotos): IdleAlbum {
  if (answer.state === 'empty') return { kind: 'empty', album: answer.settings.album };
  if (answer.state === 'notFound' || answer.photos.length === 0) return { kind: 'none' };
  return {
    kind: 'photos',
    photos: answer.photos.map(({ id, shape, url, color }) => ({ id, shape, url, color })),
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
