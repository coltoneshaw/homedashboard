import { apiUrl } from '@/lib/apiUrl';

/**
Where a film's poster is served, at the version that busts the cache.
*/
export function posterUrl(id: number, version: string): string {
  return apiUrl(`/movies/films/${id}/poster?v=${encodeURIComponent(version)}`);
}
