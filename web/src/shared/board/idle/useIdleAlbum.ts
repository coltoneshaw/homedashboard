import type { IdleAlbum } from './IdleScreen';

/**
The album the idle wall shows, from the server. This is the one place the
photos are fetched.

Until the server's route lands: the route `GET /idle/photos` is not in `lib/routes.ts`.
When it lands this reads it with `useQuery` and `api('GET /idle/photos')`
(once when the wall goes idle, again each hour and on topic `idle`), and maps
`IdlePhotos` to an `IdleAlbum`.
*/
export function useIdleAlbum(): IdleAlbum {
  return { kind: 'loading' };
}
