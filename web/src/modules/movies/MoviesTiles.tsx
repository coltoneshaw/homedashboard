import { Box, Flex, Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import { OffBoard, useFamily, useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import { Badge, Button, Dialog, Sheet, Text, Tile, Title, WhoDialog } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { filmState } from './filmState';
import { sampleFilms } from './moviesFixtures';
import { useMovies } from './moviesStore';
import { Poster } from './Poster';
import { HomeShelf, NewShelf, Queue, QueueRow, ShelfFilm } from './ServerShelf';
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
  return (
    <Tile label="Waiting for a parent">
      <Queue shelf="waiting" label="Waiting for a parent" empty="Nobody is waiting." />
    </Tile>
  );
}

/**
Films a parent said yes to.
*/
export function ComingTile() {
  return (
    <Tile label="On its way">
      <Queue shelf="coming" label="On its way" empty="Nothing on its way." />
    </Tile>
  );
}

/**
The id a shelf's full list goes by. Its subject is the shelf: new, home,
waiting or coming, or a search as `q:text`.
*/
const SHELF = 'movies.shelf';

/**
What is ready to watch at home.
*/
export function HomeShelfTile() {
  const { open } = useOpenSheet();
  return (
    <Tile
      label="Ready to watch at home"
      hint="Tap a film"
      onOpen={() => {
        open(SHELF, 'home');
      }}
    >
      <HomeShelf />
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
  if (subject === 'new' || subject === 'home') {
    return <PosterShelfSheet shelf={subject} onClose={onClose} />;
  }
  if (subject === 'waiting' || subject === 'coming') {
    return <QueueSheet shelf={subject} onClose={onClose} />;
  }
  if (subject?.startsWith('q:')) {
    return <SearchSheet text={subject.slice(2, 2 + MOST_LETTERS)} onClose={onClose} />;
  }
  return null;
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

const shelfWords = {
  new: { title: 'New releases', empty: 'Nothing new yet.' },
  home: { title: 'Ready to watch at home', empty: 'Nothing is ready yet.' },
  waiting: { title: 'Waiting for a parent', empty: 'Nobody is waiting.' },
  coming: { title: 'On its way', empty: 'Nothing on its way.' },
} as const;

function PosterShelfSheet({ shelf, onClose }: { shelf: 'new' | 'home'; onClose: () => void }) {
  const query = useShelf(shelf);
  const words = shelfWords[shelf];
  return (
    <Sheet isOpen onClose={onClose} title={words.title}>
      <QueryState query={query} errorTitle={`Could not load ${words.title.toLowerCase()}`}>
        {(films) =>
          films.length === 0 ? (
            <Text tone="quiet">{words.empty}</Text>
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

function QueueSheet({ shelf, onClose }: { shelf: 'waiting' | 'coming'; onClose: () => void }) {
  const query = useShelf(shelf);
  const words = shelfWords[shelf];
  return (
    <Sheet isOpen onClose={onClose} title={words.title}>
      <QueryState query={query} errorTitle={`Could not load ${words.title.toLowerCase()}`}>
        {(films) =>
          films.length === 0 ? (
            <Text tone="quiet">{words.empty}</Text>
          ) : (
            <Stack gap="md" maw="calc(var(--mantine-spacing-xl) * 28)">
              {films.map((film) => (
                <QueueRow key={film.id} film={film} />
              ))}
            </Stack>
          )
        }
      </QueryState>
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
