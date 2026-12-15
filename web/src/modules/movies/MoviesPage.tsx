import {
  Badge,
  Box,
  Flex,
  Button,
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
import {
  FacePicker,
  Notice,
  PageBar,
  PersonAvatar,
  samplePeople,
  SchemeToggle,
  Sheet,
  Tile,
} from '@/shared/ds';
import { Screen } from '@/shared/board';
import { filmState, isSearchMatch, stateWord } from './filmState';
import { sampleFilms, sampleFridayPick, sampleRequests } from './moviesFixtures';
import type { Film, FilmRequest } from './moviesFixtures';
import { Poster } from './Poster';

const shelfColumns = { base: 2, xs: 3, lg: 6 } as const;

/**
The Movies screen, drafted on sample data: the film for Friday's family
movie night, what is ready to watch at home, and new releases the kids can
ask for. A request waits for a parent, who says yes or not this one.
Everything lasts only on this screen until the movie library is connected.
*/
export function MoviesPage() {
  const [requests, setRequests] = useState<Readonly<Record<string, FilmRequest>>>(sampleRequests);
  const [fridayId, setFridayId] = useState<string>(sampleFridayPick);
  const [search, setSearch] = useState('');
  const [openId, setOpenId] = useState<string>();
  const [askingId, setAskingId] = useState<string>();
  const [isPicking, setIsPicking] = useState(false);

  const stateOf = (film: Film) => filmState(film, requests[film.id]);
  const asker = (film: Film) =>
    samplePeople.find((person) => person.id === requests[film.id]?.askedBy);
  const answer = (filmId: string, status: FilmRequest['status']) => {
    setRequests((previous) => {
      const request = previous[filmId];
      return request ? { ...previous, [filmId]: { ...request, status } } : previous;
    });
  };

  const found = sampleFilms.filter((film) => isSearchMatch(film, search));
  const atHome = found.filter((film) => film.shelf === 'home');
  const newOut = found.filter((film) => film.shelf === 'new');
  const waiting = sampleFilms.filter((film) => stateOf(film) === 'waiting');
  const coming = sampleFilms.filter((film) => stateOf(film) === 'coming');
  const familyFilms = sampleFilms.filter(
    (film) => film.shelf === 'home' && film.rating !== 'Grown-ups',
  );
  const friday = sampleFilms.find((film) => film.id === fridayId);
  const open = sampleFilms.find((film) => film.id === openId);
  const openState = open ? stateOf(open) : undefined;
  const openAsker = open ? asker(open) : undefined;

  const shelf = (films: readonly Film[]) =>
    films.length === 0 ? (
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
                setOpenId(film.id);
              }}
            />
          );
        })}
      </SimpleGrid>
    );

  return (
    <Screen
      active="/movies"
      people={samplePeople}
      header={<PageBar title="Movies" actions={<SchemeToggle />} />}
    >
      <Flex direction={{ base: 'column', lg: 'row' }} gap="md" flex={1}>
        <Stack gap="md" flex={{ base: 'none', lg: '7 1 0' }} miw={0}>
          <Box flex={1} display="grid">
            <Tile label="Family movie night" hint="This Friday" tone="sun" isRaised>
              {friday ? (
                <Group gap="lg" wrap="nowrap" align="stretch" flex={1}>
                  <Box flex="0 0 42%">
                    <Poster
                      film={friday}
                      isPictureOnly
                      onPress={() => {
                        setOpenId(friday.id);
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
          </Box>

          <Tile label="Waiting for a parent" h="auto">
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
                        color="sun"
                        onClick={() => {
                          answer(film.id, 'coming');
                        }}
                      >
                        Yes
                      </Button>
                      <Button
                        variant="default"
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

          <Tile label="On its way" h="auto">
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

          <Notice
            kind="not-connected"
            title="These are sample films"
            detail="Real films show up here once the movie library is connected."
          />
        </Stack>

        <Stack gap="md" flex={{ base: 'none', lg: '17 1 0' }} miw={0}>
          <TextInput
            size="lg"
            aria-label="Search for a film"
            placeholder="Search for a film"
            leftSection={<IconSearch aria-hidden />}
            value={search}
            onChange={(event) => {
              setSearch(event.currentTarget.value);
            }}
          />
          <Box flex={1} display="grid">
            <Tile label="Ready to watch at home" hint="Tap a film">
              {shelf(atHome)}
            </Tile>
          </Box>
          <Box flex={1} display="grid">
            <Tile label="New releases" hint="Tap one to ask for it">
              {shelf(newOut)}
            </Tile>
          </Box>
        </Stack>
      </Flex>

      <Sheet
        isOpen={open !== undefined}
        onClose={() => {
          setOpenId(undefined);
        }}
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
                <Badge size="lg" variant="default">
                  {open.rating}
                </Badge>
                <Badge size="lg" variant="default">
                  {open.length}
                </Badge>
              </Group>
              <Title order={2}>{open.description}</Title>
              <FilmAction
                state={openState}
                isFamily={open.rating !== 'Grown-ups'}
                isFriday={open.id === fridayId}
                {...(openAsker ? { askerName: openAsker.name } : {})}
                onFriday={() => {
                  setFridayId(open.id);
                  setOpenId(undefined);
                }}
                onAsk={() => {
                  setAskingId(open.id);
                  setOpenId(undefined);
                }}
                onAnswer={(status) => {
                  answer(open.id, status);
                }}
              />
            </Stack>
          </Flex>
        ) : null}
      </Sheet>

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
                {...(film.id === fridayId ? { word: 'Friday' } : {})}
                onPress={() => {
                  setFridayId(film.id);
                  setIsPicking(false);
                }}
              />
            ))}
          </SimpleGrid>
        </Stack>
      </Modal>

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
            setRequests((previous) => ({
              ...previous,
              [askingId]: { askedBy: personId, status: 'waiting' },
            }));
            setAskingId(undefined);
          }}
        />
      </Modal>
    </Screen>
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
          <Button size="lg" color="sun" onClick={onFriday}>
            Pick it for Friday
          </Button>
        </Stack>
      );
    }
    case 'available': {
      return (
        <Stack gap="sm" align="flex-start">
          <Text fw={700}>Not at home yet. A parent has to say yes.</Text>
          <Button size="lg" color="sun" onClick={onAsk}>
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
              color="sun"
              onClick={() => {
                onAnswer('coming');
              }}
            >
              Yes
            </Button>
            <Button
              size="lg"
              variant="default"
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
