import { API_PREFIX } from './api';

/**
The address of something the server sends as bytes, such as a poster, for an
image tag to load. Reads go through `api()`; an image cannot.
*/
export function apiUrl(path: `/${string}`): string {
  return `${API_PREFIX}${path}`;
}
