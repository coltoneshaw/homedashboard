import {
  Box,
  Flex,
  Group,
  Modal,
  Paper,
  SimpleGrid,
  Stack,
  Text,
  TextInput,
  Title,
} from '@mantine/core';
import { IconSearch } from '@tabler/icons-react';
import { useState } from 'react';
import { OffBoard, useOpenSheet } from '@/shared/board';
import type { SheetProperties } from '@/shared/board';
import {
  Badge,
  Button,
  FacePicker,
  Notice,
  PersonAvatar,
  samplePeople,
  Sheet,
  Tile,
} from '@/shared/ds';
import type { filmState } from './filmState';
import { stateWord } from './filmState';
import { sampleFilms } from './moviesFixtures';
import type { Film } from './moviesFixtures';
import { useMovies } from './moviesStore';
import { Poster } from './Poster';

/**
The id a film's sheet goes by. Its subject is the film's id.
*/
const FILM = 'movies.film';

const shelfColumns = { base: 2, xs: 3, lg: 6 } as const;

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
          <Group gap="lg" wrap="nowrap" align="stretch" flex={1}>
            <Box flex="0 0 42%">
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
        <Modal
          opened={isPicking}
          onClose={() => {
            setIsPicking(false);
          }}
          title="Pick a film for Friday"
          size="80%"
          centered
        >
          <Stack gap="md">
            <Text c="dimmed">Ready to watch at home, and good for the whole family.</Text>
            <SimpleGrid cols={{ base: 2, sm: 3, lg: 5 }} spacing="md">
              {familyFilms.map((film) => (
                <Poster
                  key={film.id}
                  film={film}
                  {...(film.id === movies.fridayId ? { word: 'Friday' } : {})}
                  onPress={() => {
                    movies.setFriday(film.id);
                    setIsPicking(false);
                  }}
                />
              ))}
            </SimpleGrid>
          </Stack>
        </Modal>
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
      {waiting.length === 0 ? <Text c="dimmed">Nobody is waiting.</Text> : null}
      {waiting.map((film) => {
        const by = asker(film);
        return (
          <Paper
            key={film.id}
            variant="lane"
            radius="md"
            p="sm"
            role="group"
            aria-label={film.title}
          >
            <Stack gap="sm">
              <Group gap="sm" wrap="nowrap">
                {by ? <PersonAvatar name={by.name} color={by.color} /> : null}
                <Stack gap={0}>
                  <Text fw={700}>{film.title}</Text>
                  <Text size="sm" c="dimmed">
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
          </Paper>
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
      {coming.length === 0 ? <Text c="dimmed">Nothing on its way.</Text> : null}
      {coming.map((film) => {
        const by = asker(film);
        return (
          <Group key={film.id} gap="sm" wrap="nowrap" role="group" aria-label={film.title}>
            {by ? <PersonAvatar name={by.name} color={by.color} /> : null}
            <Stack gap={0}>
              <Text fw={700}>{film.title}</Text>
              <Text size="sm" c="dimmed">
                {by ? `${by.name} asked · a parent said yes` : 'A parent said yes'}
              </Text>
            </Stack>
          </Group>
        );
      })}
    </Tile>
  );
}

/**
The search box. What is typed narrows both shelves, wherever they are.
*/
export function SearchTile() {
  const movies = useMovies();
  return (
    <Tile tone="group" name="Search for a film">
      <TextInput
        size="lg"
        aria-label="Search for a film"
        placeholder="Search for a film"
        leftSection={<IconSearch aria-hidden />}
        value={movies.search}
        onChange={(event) => {
          movies.setSearch(event.currentTarget.value);
        }}
      />
    </Tile>
  );
}

function Shelf({ films }: { films: readonly Film[] }) {
  const { search, fridayId, stateOf } = useMovies();
  const { open } = useOpenSheet();
  return films.length === 0 ? (
    <Text c="dimmed">{`Nothing here called "${search.trim()}".`}</Text>
  ) : (
    <SimpleGrid cols={shelfColumns} spacing="md" flex={1} style={{ gridAutoRows: '1fr' }}>
      {films.map((film) => {
        const word = film.id === fridayId ? 'Friday' : stateWord(stateOf(film));
        return (
          <Poster
            key={film.id}
            film={film}
            {...(word ? { word } : {})}
            onPress={() => {
              open(FILM, film.id);
            }}
          />
        );
      })}
    </SimpleGrid>
  );
}

/**
What is ready to watch at home.
*/
export function HomeShelfTile() {
  const { found } = useMovies();
  return (
    <Tile label="Ready to watch at home" hint="Tap a film">
      <Shelf films={found.filter((film) => film.shelf === 'home')} />
    </Tile>
  );
}

/**
New releases the children can ask for.
*/
export function NewShelfTile() {
  const { found } = useMovies();
  return (
    <Tile label="New releases" hint="Tap one to ask for it">
      <Shelf films={found.filter((film) => film.shelf === 'new')} />
    </Tile>
  );
}

/**
Says the films are sample content until the movie library is connected.
*/
export function SampleFilmsTile() {
  return (
    <Tile tone="group" name="Sample films notice">
      <Notice
        kind="not-connected"
        title="These are sample films"
        detail="Real films show up here once the movie library is connected."
      />
    </Tile>
  );
}

/**
One film full screen: what it is and what can be done with it. Asking for
one first asks who is asking.
*/
export function FilmSheet({ subject, onClose }: SheetProperties) {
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
        {...(open ? { aside: open.shelf === 'home' ? 'At home' : 'New release' } : {})}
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
      <Modal
        opened={askingId !== undefined}
        onClose={() => {
          setAskingId(undefined);
        }}
        title="Who is asking?"
        size="xl"
        centered
      >
        <FacePicker
          people={samplePeople}
          onPick={(personId) => {
            if (askingId === undefined) return;
            movies.ask(askingId, personId);
            setAskingId(undefined);
          }}
        />
      </Modal>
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
      if (isFriday) return <Text fw={700}>This is the film for Friday.</Text>;
      if (!isFamily) return <Text fw={700}>Ready to watch. One for after bedtime.</Text>;
      return (
        <Stack gap="sm" align="flex-start">
          <Text fw={700}>Ready to watch.</Text>
          <Button size="lg" kind="family" onClick={onFriday}>
            Pick it for Friday
          </Button>
        </Stack>
      );
    }
    case 'available': {
      return (
        <Stack gap="sm" align="flex-start">
          <Text fw={700}>Not at home yet. A parent has to say yes.</Text>
          <Button size="lg" kind="family" onClick={onAsk}>
            Ask for it
          </Button>
        </Stack>
      );
    }
    case 'waiting': {
      return (
        <Stack gap="sm" align="flex-start">
          <Text fw={700}>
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
        <Text fw={700}>{askerName ? `On its way. ${askerName} asked for it.` : 'On its way.'}</Text>
      );
    }
    case 'declined': {
      return <Text fw={700}>A parent said not this one.</Text>;
    }
  }
}
