import { useQuery } from '@tanstack/react-query';
import { useEffect, useState } from 'react';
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
An address for a picture's bytes to draw an image from, made while the bytes
are held and revoked the moment they change or are let go.
*/
export function usePictureUrl(picture: Blob | undefined): string | undefined {
  const [made, setMade] = useState<{ of: Blob; url: string }>();
  useEffect(() => {
    if (!picture) return undefined;
    const url = URL.createObjectURL(picture);
    setMade({ of: picture, url });
    return () => {
      URL.revokeObjectURL(url);
    };
  }, [picture]);
  // An address made for other bytes is never drawn, not for one frame.
  return picture && made?.of === picture ? made.url : undefined;
}
