import { Flex, Group, Stack } from '@mantine/core';
import type { FilmDetail } from '@/lib/wire';
import { useFamily } from '@/shared/board';
import { Badge, PersonAvatar, Sheet, Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { AnswerButtons } from './AnswerButtons';
import { AskButton } from './AskButton';
import { RetryButton } from './RetryButton';
import { FilmPoster } from './FilmPoster';
import { TmdbCredit } from './TmdbCredit';
import { useFilm } from './useFilm';
import { ageWords, requesterName, runtimeWords } from './filmWords';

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
  const askedBy =
    asker?.name ?? (film.askedByName === undefined ? undefined : requesterName(film.askedByName));
  const year = film.releaseDate?.slice(0, 4);
  return (
    <Flex direction="row" gap={{ base: 'md', sm: 'xl' }} align="flex-start">
      <Stack
        gap="sm"
        flex={{ base: '0 0 40%', sm: '0 0 30%' }}
        maw="calc(var(--mantine-spacing-xl) * 12)"
      >
        <FilmPoster id={film.id} title={film.title} version={film.posterVersion} isLabeled />
        {film.posterVersion ? <TmdbCredit /> : null}
      </Stack>
      <Stack gap="lg" flex={1} miw={0} maw="calc(var(--mantine-spacing-xl) * 28)">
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
        {film.overview ? <Text>{film.overview}</Text> : null}
        <Stack gap="sm" align="flex-start">
          <Text kind="strong">
            {film.seerrStatus === 'failed' ? 'Could not get it.' : standsWords[film.state]}
          </Text>
          {film.seerrStatus === 'failed' ? <Text>Open Seerr to look at the request.</Text> : null}
          {askedBy ? (
            <Group gap="sm">
              {asker ? <PersonAvatar name={asker.name} color={asker.color} size="sm" /> : null}
              <Text>{`${askedBy} asked`}</Text>
            </Group>
          ) : null}
          <AskButton film={film} size="lg" />
          <AnswerButtons film={film} />
          <RetryButton film={film} />
        </Stack>
      </Stack>
    </Flex>
  );
}
