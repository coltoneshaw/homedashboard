import { Box, Group, SimpleGrid, Stack, UnstyledButton } from '@mantine/core';
import { useElementSize, useMediaQuery } from '@mantine/hooks';
import type { Film } from '@/lib/wire';
import { useFamily, useOpenSheet } from '@/shared/board';
import { FIT_QUERY, FitList, PersonAvatar, Text, Tile } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { AnswerButtons } from './AnswerButtons';
import { FilmPoster } from './FilmPoster';
import { stateWord } from './filmState';
import { ageWords } from './filmWords';
import { useShelf } from './useShelf';

const FILM = 'movies.film';
const SHELF = 'movies.shelf';

/**
One film of a shelf: its poster, its title, and a short word when it has been
asked for. Pressing it opens the film sheet.
*/
export function ShelfFilm({ film }: { film: Film }) {
  const { open } = useOpenSheet();
  const word = stateWord(film.state);
  return (
    <UnstyledButton
      w="100%"
      aria-label={film.title}
      onClick={() => {
        open(FILM, String(film.id));
      }}
    >
      <Stack gap="xs">
        {/* On a board that fits its window the poster steps down to the shelf's height. */}
        <Box maw="calc((var(--shelf-h, 100em) - 8em) * 2 / 3)">
          <FilmPoster id={film.id} title={film.title} version={film.posterVersion} />
        </Box>
        <Text kind="strong" lineClamp={2}>
          {film.title}
        </Text>
        <Text size="sm" tone="quiet">
          {word ? `${ageWords[film.age]} · ${word}` : ageWords[film.age]}
        </Text>
      </Stack>
    </UnstyledButton>
  );
}

/**
A shelf of posters from the server, as many as the tile holds and "+N more"
for the rest. A shelf with nothing on it says so in plain words.
*/
function PosterShelf({
  shelf,
  label,
  empty,
}: {
  shelf: 'new' | 'home';
  label: string;
  empty: string;
}) {
  const query = useShelf(shelf);
  const { open } = useOpenSheet();
  const isPhone = useMediaQuery('(max-width: 36em)');
  // On a window a board fits, the tile is as tall as its rows, not its films:
  // the posters take their height from it, so a row of whole posters shows.
  const isFitted = useMediaQuery(FIT_QUERY);
  const { ref, height } = useElementSize();
  return (
    <QueryState query={query} errorTitle={`Could not load ${label.toLowerCase()}`}>
      {(films) =>
        films.length === 0 ? (
          <Text tone="quiet">{empty}</Text>
        ) : (
          <Box
            ref={ref}
            h="100%"
            display="flex"
            style={{
              flexDirection: 'column',
              ...(isFitted && height > 0 && { '--shelf-h': `${String(height)}px` }),
            }}
          >
            <FitList
              label={label}
              noun="films"
              items={films}
              keyOf={(film) => String(film.id)}
              isCards
              cardWidth={isPhone ? 'narrow' : 'poster'}
              signature={films.map((film) => `${String(film.id)}:${film.state}`).join(',')}
              onMore={() => {
                open(SHELF, shelf);
              }}
            >
              {(film) => <ShelfFilm film={film} />}
            </FitList>
          </Box>
        )
      }
    </QueryState>
  );
}

/**
The New releases shelf from the server.
*/
export function NewShelf() {
  return <PosterShelf shelf="new" label="New releases" empty="Nothing new yet." />;
}

/**
The Ready to watch at home shelf from the server.
*/
export function HomeShelf() {
  return <PosterShelf shelf="home" label="Ready to watch at home" empty="Nothing is ready yet." />;
}

/**
Whether Seerr could not get a film: it is in the coming shelf but not on its
way.
*/
function isNotComing(film: Film): boolean {
  return film.seerrStatus === 'failed';
}

/**
What a queue row says under the title: who asked and where it stands, in
plain words, each a short phrase. A film the system could not get says so; a
film a parent turned down says so too, wherever the server sent it.
*/
function queueLine(film: Film, askedBy: string | undefined): string {
  const who = askedBy ? `${askedBy} asked` : undefined;
  let stands: string;
  if (film.state === 'declined') stands = 'a parent said no';
  else if (isNotComing(film)) stands = 'could not get it';
  else if (film.state === 'coming') stands = 'a parent said yes';
  else stands = ageWords[film.age];
  return who ? `${who} · ${stands}` : stands.charAt(0).toUpperCase() + stands.slice(1);
}

/**
One film in a queue: a face for who asked when they are one of the family,
the title, and a quiet line. Pressing it opens the film sheet.
*/
export function QueueRow({ film }: { film: Film }) {
  const { people } = useFamily();
  const { open } = useOpenSheet();
  const asker = film.askedBy === undefined ? undefined : people.find((p) => p.id === film.askedBy);
  const askedBy = asker?.name ?? film.askedByName;
  return (
    <Stack gap="xs">
      <UnstyledButton
        w="100%"
        aria-label={film.title}
        onClick={() => {
          open(FILM, String(film.id));
        }}
      >
        <Group gap="sm" wrap="nowrap">
          {asker ? <PersonAvatar name={asker.name} color={asker.color} /> : null}
          <Stack gap={0} style={{ minWidth: 0 }}>
            <Text kind="strong" lineClamp={2}>
              {film.title}
            </Text>
            <Text size="sm" tone="quiet">
              {queueLine(film, askedBy)}
            </Text>
          </Stack>
        </Group>
      </UnstyledButton>
      <AnswerButtons film={film} />
    </Stack>
  );
}

/**
A queue of films from the server as rows, as many as the tile holds and
"+N more" for the rest: Waiting for a parent, or On its way.
*/
export function Queue({
  shelf,
  label,
  empty,
}: {
  shelf: 'waiting' | 'coming';
  label: string;
  empty: string;
}) {
  const query = useShelf(shelf);
  return (
    <QueryState query={query} errorTitle={`Could not load ${label.toLowerCase()}`}>
      {(sent) => {
        // On its way lists only what is coming; what Seerr could not get is
        // named on its own line under it.
        const films = shelf === 'coming' ? sent.filter((film) => !isNotComing(film)) : sent;
        const notComing = shelf === 'coming' ? sent.filter((film) => isNotComing(film)) : [];
        return (
          <Stack gap="xs" flex={1} mih={0}>
            {films.length === 0 ? (
              <Text tone="quiet">{empty}</Text>
            ) : (
              <QueueList shelf={shelf} label={label} films={films} />
            )}
            {notComing.length === 0 ? null : (
              <Text size="sm" tone="quiet" truncate>
                {`Could not get: ${notComing.map((film) => film.title).join(', ')}`}
              </Text>
            )}
          </Stack>
        );
      }}
    </QueryState>
  );
}

function QueueList({
  shelf,
  label,
  films,
}: {
  shelf: 'waiting' | 'coming';
  label: string;
  films: readonly Film[];
}) {
  const { open } = useOpenSheet();
  return (
          <FitList
            label={label}
            noun="films"
            items={films}
            keyOf={(film) => String(film.id)}
            signature={films
              .map((film) => `${film.id}:${film.state}:${film.seerrStatus ?? ''}`)
              .join(',')}
            onMore={() => {
              open(SHELF, shelf);
            }}
          >
            {(film) => <QueueRow film={film} />}
          </FitList>
  );
}

const made = ['The Night Kite', 'Paper Boats', 'Lantern Parade'];

/**
The gallery's drawing of a poster shelf: three made-up films with no poster.
*/
function PosterPreview({ label }: { label: string }) {
  return (
    <Tile label={label} hint="Tap a film">
      <SimpleGrid cols={3} spacing="sm">
        {made.map((title, place) => (
          <FilmPoster key={title} id={place + 1} title={title} />
        ))}
      </SimpleGrid>
    </Tile>
  );
}

/**
The gallery's drawing of New releases.
*/
export function NewShelfPreview() {
  return <PosterPreview label="New releases" />;
}

/**
The gallery's drawing of Ready to watch at home.
*/
export function HomeShelfPreview() {
  return <PosterPreview label="Ready to watch at home" />;
}

/**
The gallery's drawing of a queue: two made-up films and a line each.
*/
function QueuePreview({ label, line }: { label: string; line: string }) {
  return (
    <Tile label={label}>
      <Stack gap="sm">
        {made.slice(0, 2).map((title) => (
          <Stack key={title} gap={0}>
            <Text kind="strong">{title}</Text>
            <Text size="sm" tone="quiet">
              {line}
            </Text>
          </Stack>
        ))}
      </Stack>
    </Tile>
  );
}

/**
The gallery's drawing of Waiting for a parent.
*/
export function WaitingPreview() {
  return <QueuePreview label="Waiting for a parent" line="Fi asked · 7 and up" />;
}

/**
The gallery's drawing of On its way.
*/
export function ComingPreview() {
  return <QueuePreview label="On its way" line="Wren asked · a parent said yes" />;
}
