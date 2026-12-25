import { SimpleGrid, Stack } from '@mantine/core';
import { useOpenSheet } from '@/shared/board';
import type { SheetProperties, WidgetProperties } from '@/shared/board';
import { Sheet, Text, Tile, tileSpan } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { HeadSearch } from './SearchTile';
import { HomeShelf, NewShelf, Queue, QueueRow, ShelfFilm } from './ServerShelf';
import { MOST_LETTERS, useFilmSearch } from './useFilmSearch';
import { useShelf } from './useShelf';
import { serverFilmId } from './filmWords';
import { ServerFilmSheet } from './ServerFilmSheet';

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
export function NewShelfTile({ size }: WidgetProperties<Record<string, never>>) {
  const { open } = useOpenSheet();
  // Three columns or more have room for a search box in the head.
  const isWide = tileSpan(size).cols >= 3;
  return (
    <Tile
      label="New releases"
      {...(isWide ? { actions: <HeadSearch /> } : { hint: 'Tap a film' })}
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
One film full screen: what it is and what can be done with it. A subject that
is not a server film id opens nothing.
*/
export function FilmSheet({ subject, onClose }: SheetProperties) {
  const serverId = serverFilmId(subject);
  return serverId === undefined ? null : <ServerFilmSheet id={serverId} onClose={onClose} />;
}
