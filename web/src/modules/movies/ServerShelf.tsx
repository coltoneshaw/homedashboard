import { SimpleGrid, Stack, UnstyledButton } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import type { Film } from '@/lib/wire';
import { useOpenSheet } from '@/shared/board';
import { FitList, Text, Tile } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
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
      maw="12rem"
      aria-label={film.title}
      onClick={() => {
        open(FILM, String(film.id));
      }}
    >
      <Stack gap="xs">
        <FilmPoster id={film.id} title={film.title} version={film.posterVersion} />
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
The New releases shelf from the server, as many posters as the tile holds
and "+N more" for the rest. Nothing on the shelf says so in words.
*/
export function NewShelf() {
  const query = useShelf('new');
  const { open } = useOpenSheet();
  const isPhone = useMediaQuery('(max-width: 36em)');
  return (
    <QueryState query={query} errorTitle="Could not load new releases">
      {(films) =>
        films.length === 0 ? (
          <Text tone="quiet">Nothing new yet.</Text>
        ) : (
          <FitList
            label="New releases"
            noun="films"
            items={films}
            keyOf={(film) => String(film.id)}
            isCards
            cardWidth={isPhone ? 'narrow' : 'wide'}
            signature={films.map((film) => `${film.id}:${film.state}`).join(',')}
            onMore={() => {
              open(SHELF, 'new');
            }}
          >
            {(film) => <ShelfFilm film={film} />}
          </FitList>
        )
      }
    </QueryState>
  );
}

/**
The gallery's drawing of New releases: three made-up films with no poster.
*/
export function NewShelfPreview() {
  return (
    <Tile label="New releases" hint="Tap one to ask for it">
      <SimpleGrid cols={3} spacing="sm">
        {['The Night Kite', 'Paper Boats', 'Lantern Parade'].map((title, place) => (
          <FilmPoster key={title} id={place + 1} title={title} />
        ))}
      </SimpleGrid>
    </Tile>
  );
}
