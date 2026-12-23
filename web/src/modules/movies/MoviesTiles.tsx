import { useMediaQuery } from '@mantine/hooks';
import { Box, Flex, Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import { OffBoard, useFamily, useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import {
  Badge,
  Button,
  Dialog,
  FitList,
  Panel,
  PersonAvatar,
  Sheet,
  Text,
  Tile,
  Title,
  WhoDialog,
} from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { filmState } from './filmState';
import { stateWord } from './filmState';
import { sampleFilms } from './moviesFixtures';
import type { Film } from './moviesFixtures';
import { useMovies } from './moviesStore';
import { Poster } from './Poster';
import { NewShelf, ShelfFilm } from './ServerShelf';
import { MOST_LETTERS, useFilmSearch } from './useFilmSearch';
import { useShelf } from './useShelf';
import { serverFilmId } from './filmWords';
import { ServerFilmSheet } from './ServerFilmSheet';

/**
The id a film's sheet goes by. Its subject is the film's id.
*/
const FILM = 'movies.film';

/**
The film for Friday's family movie night, and changing it.
*/
export function FridayTile() {
  const movies = useMovies();
  const { open } = useOpenSheet();
  const [isPicking, setIsPicking] = useState(false);
  const friday = sampleFilms.find((film) => film.id === movies.fridayId);
  const familyFilms = sampleFilms.filter(
    (film) => film.shelf === 'home' && film.rating !== 'Grown-ups',
  );
  return (
    <>
      <Tile label="Family movie night" hint="This Friday" tone="sun" isRaised>
        {friday ? (
          <Group gap="md" wrap="nowrap" align="stretch" flex={1}>
            <Box flex={{ base: '0 1 30%', xs: '0 1 42%' }} miw={0}>
              <Poster
                film={friday}
                isPictureOnly
                onPress={() => {
                  open(FILM, friday.id);
                }}
              />
            </Box>
            <Stack gap="sm" justify="center" flex={1} miw={0}>
              <Title order={2}>{friday.title}</Title>
              <Text>{`${friday.rating} · ${friday.length}`}</Text>
              <Box>
                <Button
                  onClick={() => {
                    setIsPicking(true);
                  }}
                >
                  Change the film
                </Button>
              </Box>
            </Stack>
          </Group>
        ) : null}
      </Tile>
      <OffBoard>
        <Dialog
          opened={isPicking}
          onClose={() => {
            setIsPicking(false);
          }}
          title="Pick a film for Friday"
          size="80%"
          centered
        >
          <Stack gap="md">
            <Text tone="quiet">Ready to watch at home, and good for the whole family.</Text>
            <SimpleGrid cols={{ base: 2, sm: 3, lg: 5 }} spacing="md">
              {familyFilms.map((film) => (
                <Poster
                  key={film.id}
                  film={film}
                  isTitleWhole
                  {...(film.id === movies.fridayId ? { word: 'Friday' } : {})}
                  onPress={() => {
                    movies.setFriday(film.id);
                    setIsPicking(false);
                  }}
                />
              ))}
            </SimpleGrid>
          </Stack>
        </Dialog>
      </OffBoard>
    </>
  );
}

/**
Films the children asked for, waiting on a parent's yes or no.
*/
export function WaitingTile() {
  const { stateOf, asker, answer } = useMovies();
  const waiting = sampleFilms.filter((film) => stateOf(film) === 'waiting');
  return (
    <Tile label="Waiting for a parent">
      {waiting.length === 0 ? <Text tone="quiet">Nobody is waiting.</Text> : null}
      {waiting.map((film) => {
        const by = asker(film);
        return (
          <Panel key={film.id} kind="lane" radius="md" p="sm" role="group" aria-label={film.title}>
            <Stack gap="sm">
              <Group gap="sm" wrap="nowrap">
                {by ? <PersonAvatar name={by.name} color={by.color} /> : null}
                <Stack gap={0}>
                  <Text kind="strong">{film.title}</Text>
                  <Text size="sm" tone="quiet">
                    {by ? `${by.name} asked · ${film.rating}` : film.rating}
                  </Text>
                </Stack>
              </Group>
              <Group gap="sm">
                <Button
                  kind="family"
                  onClick={() => {
                    answer(film.id, 'coming');
                  }}
                >
                  Yes
                </Button>
                <Button
                  kind="quiet"
                  onClick={() => {
                    answer(film.id, 'declined');
                  }}
                >
                  Not this one
                </Button>
              </Group>
            </Stack>
          </Panel>
        );
      })}
    </Tile>
  );
}

/**
Films a parent said yes to.
*/
export function ComingTile() {
  const { stateOf, asker } = useMovies();
  const coming = sampleFilms.filter((film) => stateOf(film) === 'coming');
  return (
    <Tile label="On its way">
      {coming.length === 0 ? <Text tone="quiet">Nothing on its way.</Text> : null}
      {coming.map((film) => {
        const by = asker(film);
        return (
          <Group key={film.id} gap="sm" wrap="nowrap" role="group" aria-label={film.title}>
            {by ? <PersonAvatar name={by.name} color={by.color} /> : null}
            <Stack gap={0}>
              <Text kind="strong">{film.title}</Text>
              <Text size="sm" tone="quiet">
                {by ? `${by.name} asked · a parent said yes` : 'A parent said yes'}
              </Text>
            </Stack>
          </Group>
        );
      })}
    </Tile>
  );
}

type ShelfKey = 'home';

const shelfNames = { home: 'Ready to watch at home' } as const;

/**
The id a shelf's full list goes by. Its subject is the shelf, home or new.
*/
const SHELF = 'movies.shelf';

function PosterFor({ film }: { film: Film }) {
  const { fridayId, stateOf } = useMovies();
  const { open } = useOpenSheet();
  const word = film.id === fridayId ? 'Friday' : stateWord(stateOf(film));
  return (
    <Poster
      film={film}
      {...(word ? { word } : {})}
      onPress={() => {
        open(FILM, film.id);
      }}
    />
  );
}

function Shelf({ shelf }: { shelf: ShelfKey }) {
  const { found, stateOf } = useMovies();
  const { open } = useOpenSheet();
  const isPhone = useMediaQuery('(max-width: 36em)');
  const films = found.filter((film) => film.shelf === shelf);
  return (
    <FitList
      label={shelfNames[shelf]}
      noun="films"
      items={films}
      keyOf={(film) => film.id}
      isCards
      cardWidth={isPhone ? 'narrow' : 'wide'}
      signature={films.map((film) => `${film.id}:${stateWord(stateOf(film))}`).join(',')}
      onMore={() => {
        open(SHELF, shelf);
      }}
    >
      {(film) => <PosterFor film={film} />}
    </FitList>
  );
}

/**
What is ready to watch at home.
*/
export function HomeShelfTile() {
  return (
    <Tile label="Ready to watch at home" hint="Tap a film">
      <Shelf shelf="home" />
    </Tile>
  );
}

/**
New releases the children can ask for.
*/
export function NewShelfTile() {
  const { open } = useOpenSheet();
  return (
    <Tile
      label="New releases"
      hint="Tap a film"
      onOpen={() => {
        open(SHELF, 'new');
      }}
    >
      <NewShelf />
    </Tile>
  );
}

/**
Every film on a shelf, for when its tile has room for only some.
*/
export function ShelfSheet({ subject, onClose }: SheetProperties) {
  if (subject === 'new') return <NewShelfSheet onClose={onClose} />;
  if (subject?.startsWith('q:'))
    return <SearchSheet text={subject.slice(2, 2 + MOST_LETTERS)} onClose={onClose} />;
  return <HomeShelfSheet subject={subject} onClose={onClose} />;
}

/**
Every film a search found, for when its tile has room for only some.
*/
function SearchSheet({ text, onClose }: { text: string; onClose: () => void }) {
  const { query } = useFilmSearch(text);
  return (
    <Sheet isOpen onClose={onClose} title={`Search: ${text}`}>
      <QueryState query={query} errorTitle="Could not search">
        {({ films, isLive }) =>
          films.length === 0 ? (
            <Text tone="quiet">
              {isLive
                ? `Nothing found for "${text}".`
                : 'Search cannot reach the movie service right now.'}
            </Text>
          ) : (
            <SimpleGrid cols={{ base: 3, sm: 5, md: 6, lg: 8 }} spacing="md">
              {films.map((film) => (
                <ShelfFilm key={film.id} film={film} />
              ))}
            </SimpleGrid>
          )
        }
      </QueryState>
    </Sheet>
  );
}

function NewShelfSheet({ onClose }: { onClose: () => void }) {
  const query = useShelf('new');
  return (
    <Sheet isOpen onClose={onClose} title="New releases">
      <QueryState query={query} errorTitle="Could not load new releases">
        {(films) =>
          films.length === 0 ? (
            <Text tone="quiet">Nothing new yet.</Text>
          ) : (
            <SimpleGrid cols={{ base: 3, sm: 5, md: 6, lg: 8 }} spacing="md">
              {films.map((film) => (
                <ShelfFilm key={film.id} film={film} />
              ))}
            </SimpleGrid>
          )
        }
      </QueryState>
    </Sheet>
  );
}

function HomeShelfSheet({ subject, onClose }: SheetProperties) {
  const { found } = useMovies();
  const shelf: ShelfKey | undefined = subject === 'home' ? subject : undefined;
  const films = shelf ? found.filter((film) => film.shelf === shelf) : [];
  return (
    <Sheet isOpen={shelf !== undefined} onClose={onClose} title={shelf ? shelfNames[shelf] : ''}>
      <SimpleGrid cols={{ base: 2, sm: 3, lg: 5 }} spacing="md">
        {films.map((film) => (
          <PosterFor key={film.id} film={film} />
        ))}
      </SimpleGrid>
    </Sheet>
  );
}

/**
One film full screen: what it is and what can be done with it. Asking for
one first asks who is asking.
*/
export function FilmSheet({ subject, onClose }: SheetProperties) {
  const serverId = serverFilmId(subject);
  return serverId === undefined ? (
    <SampleFilmSheet subject={subject} onClose={onClose} />
  ) : (
    <ServerFilmSheet id={serverId} onClose={onClose} />
  );
}

/**
A sample film has no server row, so its sheet stays on the sample store. Goes
with the sample fixtures in WB1 part 2.
*/
function SampleFilmSheet({ subject, onClose }: SheetProperties) {
  const { people: family } = useFamily();
  const movies = useMovies();
  const [askingId, setAskingId] = useState<string>();
  const open = sampleFilms.find((film) => film.id === subject);
  const openState = open ? movies.stateOf(open) : undefined;
  const openAsker = open ? movies.asker(open) : undefined;
  return (
    <>
      <Sheet
        isOpen={open !== undefined}
        onClose={onClose}
        title={open?.title ?? ''}
        {...(open ? { aside: open.shelf === 'home' ? 'At home' : 'Asked for' } : {})}
      >
        {open && openState ? (
          <Flex direction={{ base: 'column', sm: 'row' }} gap="xl" h="100%">
            <Box flex={{ base: 'none', sm: '0 0 30%' }}>
              <Poster film={open} isPictureOnly />
            </Box>
            <Stack gap="xl" justify="center" flex={1} maw="calc(var(--mantine-spacing-xl) * 28)">
              <Group gap="sm">
                <Badge size="lg" tone="plain">
                  {open.rating}
                </Badge>
                <Badge size="lg" tone="plain">
                  {open.length}
                </Badge>
              </Group>
              <Title order={2}>{open.description}</Title>
              <FilmAction
                state={openState}
                isFamily={open.rating !== 'Grown-ups'}
                isFriday={open.id === movies.fridayId}
                {...(openAsker ? { askerName: openAsker.name } : {})}
                onFriday={() => {
                  movies.setFriday(open.id);
                  onClose();
                }}
                onAsk={() => {
                  setAskingId(open.id);
                  onClose();
                }}
                onAnswer={(status) => {
                  movies.answer(open.id, status);
                }}
              />
            </Stack>
          </Flex>
        ) : null}
      </Sheet>
      <WhoDialog
        opened={askingId !== undefined}
        title="Who is asking?"
        people={family}
        onPick={(personId) => {
          if (askingId !== undefined) movies.ask(askingId, personId);
        }}
        onClose={() => {
          setAskingId(undefined);
        }}
      />
    </>
  );
}

interface FilmActionProperties {
  state: ReturnType<typeof filmState>;
  /**
  Whether the film suits family movie night.
  */
  isFamily: boolean;
  isFriday: boolean;
  askerName?: string;
  onFriday: () => void;
  onAsk: () => void;
  onAnswer: (status: 'coming' | 'declined') => void;
}

/**
What can be done with an open film, by where it stands.
*/
function FilmAction({
  state,
  isFamily,
  isFriday,
  askerName,
  onFriday,
  onAsk,
  onAnswer,
}: FilmActionProperties) {
  switch (state) {
    case 'home': {
      if (isFriday) return <Text kind="strong">This is the film for Friday.</Text>;
      if (!isFamily) return <Text kind="strong">Ready to watch. One for after bedtime.</Text>;
      return (
        <Stack gap="sm" align="flex-start">
          <Text kind="strong">Ready to watch.</Text>
          <Button size="lg" kind="family" onClick={onFriday}>
            Pick it for Friday
          </Button>
        </Stack>
      );
    }
    case 'available': {
      return (
        <Stack gap="sm" align="flex-start">
          <Text kind="strong">Not at home yet. A parent has to say yes.</Text>
          <Button size="lg" kind="family" onClick={onAsk}>
            Ask for it
          </Button>
        </Stack>
      );
    }
    case 'waiting': {
      return (
        <Stack gap="sm" align="flex-start">
          <Text kind="strong">
            {askerName ? `${askerName} asked. Waiting for a parent.` : 'Waiting for a parent.'}
          </Text>
          <Group gap="sm">
            <Button
              size="lg"
              kind="family"
              onClick={() => {
                onAnswer('coming');
              }}
            >
              Yes
            </Button>
            <Button
              size="lg"
              kind="quiet"
              onClick={() => {
                onAnswer('declined');
              }}
            >
              Not this one
            </Button>
          </Group>
        </Stack>
      );
    }
    case 'coming': {
      return (
        <Text kind="strong">
          {askerName ? `On its way. ${askerName} asked for it.` : 'On its way.'}
        </Text>
      );
    }
    case 'declined': {
      return <Text kind="strong">A parent said not this one.</Text>;
    }
  }
}
