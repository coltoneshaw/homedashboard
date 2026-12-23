import { Flex, Group, Stack } from '@mantine/core';
import type { FilmDetail } from '@/lib/wire';
import { useFamily } from '@/shared/board';
import { Badge, PersonAvatar, Sheet, Text, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { FilmPoster } from './FilmPoster';
import { TmdbCredit } from './TmdbCredit';
import { useFilm } from './useFilm';
import { runtimeWords } from './filmWords';

/**
The words for who a film is for. The server decides which; this only says it.
*/
const ageWords = {
  everyone: 'For everyone',
  sevenUp: '7 and up',
  grownUps: 'Grown-ups',
} as const satisfies Record<FilmDetail['age'], string>;

/**
The words for where a film stands.
*/
const standsWords = {
  home: 'Ready to watch at home.',
  available: 'Not at home yet.',
  waiting: 'Waiting for a parent.',
  coming: 'On its way.',
  declined: 'A parent said not this one.',
} as const satisfies Record<FilmDetail['state'], string>;

/**
A film the server keeps, drawn full screen: poster, who it is for, how long,
what it is about, where it stands and who asked.
*/
export function ServerFilmSheet({ id, onClose }: { id: number; onClose: () => void }) {
  const query = useFilm(id);
  return (
    <Sheet isOpen onClose={onClose} title={query.data?.title ?? ''}>
      <QueryState query={query} errorTitle="Could not open this film">
        {(film) => <FilmBody film={film} />}
      </QueryState>
    </Sheet>
  );
}

function FilmBody({ film }: { film: FilmDetail }) {
  const { people } = useFamily();
  const asker = film.askedBy === undefined ? undefined : people.find((p) => p.id === film.askedBy);
  const askedBy = asker?.name ?? film.askedByName;
  const year = film.releaseDate?.slice(0, 4);
  return (
    <Flex direction={{ base: 'column', sm: 'row' }} gap="xl" h="100%">
      <Stack
        gap="sm"
        flex={{ base: 'none', sm: '0 0 30%' }}
        maw="calc(var(--mantine-spacing-xl) * 12)"
      >
        <FilmPoster id={film.id} title={film.title} version={film.posterVersion} />
        {film.posterVersion ? <TmdbCredit /> : null}
      </Stack>
      <Stack gap="xl" justify="center" flex={1} maw="calc(var(--mantine-spacing-xl) * 28)">
        <Group gap="sm">
          <Badge size="lg" tone="plain">
            {ageWords[film.age]}
          </Badge>
          {year ? (
            <Badge size="lg" tone="plain">
              {year}
            </Badge>
          ) : null}
          {film.runtimeMin ? (
            <Badge size="lg" tone="plain">
              {runtimeWords(film.runtimeMin)}
            </Badge>
          ) : null}
        </Group>
        {film.overview ? <Title order={2}>{film.overview}</Title> : null}
        <Stack gap="sm" align="flex-start">
          <Text kind="strong">{standsWords[film.state]}</Text>
          {askedBy ? (
            <Group gap="sm">
              {asker ? <PersonAvatar name={asker.name} color={asker.color} size="sm" /> : null}
              <Text>{`${askedBy} asked`}</Text>
            </Group>
          ) : null}
        </Stack>
      </Stack>
    </Flex>
  );
}
