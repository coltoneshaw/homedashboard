import { useQuery } from '@tanstack/react-query';
import { useEffect, useRef } from 'react';
import type { RefObject } from 'react';
import { apiBlob } from '@/lib/api';
import { houseKeys } from './useHouse';

/**
How often a camera's picture is asked for again. The server keeps one for
this long, so asking faster only asks for the same one.
*/
const PICTURE_EVERY = 10_000;

/**
A camera's picture, asked for again every 10 seconds while `isWatched`, and
not at all when it is not: nothing is asked for a house with no cameras, or
a tile nobody can see. The answer is the picture's bytes; it is not kept
once nothing reads it, and a change of reader drops it with every other
answer that was sent to the one before.
*/
export function useCameraPicture(id: string, isWatched: boolean) {
  return useQuery({
    queryKey: houseKeys.sub('picture', { id }),
    queryFn: () => apiBlob('GET /house/cameras/{id}/snapshot', { path: { id } }),
    enabled: isWatched,
    refetchInterval: isWatched ? PICTURE_EVERY : false,
    staleTime: PICTURE_EVERY,
    gcTime: 0,
    retry: false,
  });
}

/**
Draws a picture's bytes in an image: the image's address is made while the
bytes are held and revoked the moment they change or are let go, so no
address outlives its picture. Give the result to the image's `ref`.
*/
export function usePictureOn(picture: Blob | undefined): RefObject<HTMLImageElement | null> {
  const image = useRef<HTMLImageElement | null>(null);
  useEffect(() => {
    const element = image.current;
    if (!picture || !element) return undefined;
    const url = URL.createObjectURL(picture);
    element.src = url;
    return () => {
      element.removeAttribute('src');
      URL.revokeObjectURL(url);
    };
  }, [picture]);
  return image;
}
