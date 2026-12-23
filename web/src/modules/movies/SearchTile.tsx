import { TextInput } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconSearch } from '@tabler/icons-react';
import { useState } from 'react';
import { useOpenSheet } from '@/shared/board';
import { FitList, Icon, Text, Tile } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { ShelfFilm } from './ServerShelf';
import { useFilmSearch } from './useFilmSearch';

/**
The search box, and under it the films the server finds for what is typed.
*/
export function SearchTile() {
  const [typed, setTyped] = useState('');
  const { query, isSearching, searched } = useFilmSearch(typed);
  const isPhone = useMediaQuery('(max-width: 36em)');
  const { open } = useOpenSheet();
  return (
    <Tile tone="group" name="Search for a film">
      <TextInput
        size="lg"
        aria-label="Search for a film"
        placeholder="Search for a film"
        leftSection={<Icon of={IconSearch} />}
        value={typed}
        onChange={(event) => {
          setTyped(event.currentTarget.value);
        }}
      />
      {isSearching ? (
        <QueryState query={query} errorTitle="Could not search">
          {(films) =>
            films.length === 0 ? (
              <Text tone="quiet">{`Nothing found for "${searched}".`}</Text>
            ) : (
              <FitList
                label="Search results"
                noun="films"
                items={films}
                keyOf={(film) => String(film.id)}
                isCards
                cardWidth={isPhone ? 'narrow' : 'poster'}
                signature={films.map((film) => `${film.id}:${film.state}`).join(',')}
                onMore={() => {
                  open('movies.shelf', `q:${searched}`);
                }}
              >
                {(film) => <ShelfFilm film={film} />}
              </FitList>
            )
          }
        </QueryState>
      ) : null}
    </Tile>
  );
}
