import { Box, Image } from '@mantine/core';
import { IconMovie } from '@tabler/icons-react';
import { useState } from 'react';
import { apiUrl } from '@/lib/apiUrl';
import { Icon, Panel, Text } from '@/shared/ds';

interface FilmPosterProperties {
  /**
  The film's id on the server.
  */
  id: number;
  title: string;
  /**
  The poster's version from the server; left out when the film has no poster.
  */
  version?: string | undefined;
  /**
  A thumbnail beside words: a drawn stand-in shows only the picture, since the
  title is written next to it.
  */
  isThumb?: boolean;
  /**
  The title is written right beside or under the poster at full size: a drawn
  stand-in keeps its big icon and leaves the title out, so it is not said twice.
  */
  isLabeled?: boolean;
}

/**
A film's poster from our own poster route, at a fixed 2 to 3 shape so nothing
moves when it loads. A drawn block with the title stands in when the film has
no poster or the image does not load.
*/
/** Where a film's poster is served, at the version that busts the cache. */
export function posterUrl(id: number, version: string): string {
  return apiUrl(`/movies/films/${id}/poster?v=${encodeURIComponent(version)}`);
}

export function FilmPoster({
  id,
  title,
  version,
  isThumb = false,
  isLabeled = false,
}: FilmPosterProperties) {
  const [failed, setFailed] = useState<string>();
  const source = version ? posterUrl(id, version) : undefined;
  const isDrawn = source === undefined || failed === source;
  return (
    <Box w="100%" style={{ aspectRatio: '2 / 3' }}>
      {isDrawn ? (
        <Panel kind="surface" radius="md" p={isThumb ? 0 : 'sm'} h="100%">
          <Box
            h="100%"
            style={{
              display: 'flex',
              flexDirection: 'column',
              alignItems: 'center',
              justifyContent: 'center',
              gap: 'var(--mantine-spacing-sm)',
            }}
          >
            <Icon of={IconMovie} size={isThumb ? 'md' : 'xl'} />
            {isThumb || isLabeled ? null : (
              <Text kind="strong" ta="center">
                {title}
              </Text>
            )}
          </Box>
        </Panel>
      ) : (
        <Image
          src={source}
          alt={`Poster of ${title}`}
          w="100%"
          h="100%"
          fit="cover"
          loading="lazy"
          radius="md"
          onError={() => {
            setFailed(source);
          }}
        />
      )}
    </Box>
  );
}
