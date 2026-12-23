import { TextInput } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { IconSearch, IconX } from '@tabler/icons-react';
import { useRef, useState } from 'react';
import { useOpenSheet } from '@/shared/board';
import { Callout, FitList, Icon, IconButton, Text, Tile } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { ShelfFilm } from './ServerShelf';
import { MOST_LETTERS, useFilmSearch } from './useFilmSearch';

/**
The search box, and under it the films the server finds for what is typed.
*/
export function SearchTile() {
  const [typed, setTyped] = useState('');
  const box = useRef<HTMLInputElement>(null);
  const { query, isSearching, isLoading, searched, heldSentence } = useFilmSearch(typed);
  const isPhone = useMediaQuery('(max-width: 36em)');
  const { open } = useOpenSheet();
  const hasAnswer = query.data !== undefined || (query.isError && !heldSentence);
  return (
    <Tile tone="group" name="Search for a film">
      <TextInput
        ref={box}
        size="lg"
        aria-label="Search for a film"
        placeholder="Search for a film"
        maxLength={MOST_LETTERS}
        leftSection={<Icon of={IconSearch} />}
        rightSection={
          typed === '' ? null : (
            <IconButton
              label="Clear search"
              icon={IconX}
              onClick={() => {
                setTyped('');
                box.current?.focus();
              }}
            />
          )
        }
        value={typed}
        onChange={(event) => {
          setTyped(event.currentTarget.value);
        }}
      />
      {heldSentence ? (
        <Callout kind="attention" title="Search is resting">
          {heldSentence}
        </Callout>
      ) : null}
      {isLoading ? <Text tone="quiet">Searching...</Text> : null}
      {isSearching && hasAnswer ? (
        <QueryState query={query} errorTitle="Could not search">
          {({ films, isLive }) => {
            if (films.length === 0) {
              return (
                <Text tone="quiet">
                  {isLive
                    ? `Nothing found for "${searched}".`
                    : 'Search cannot reach the movie service right now.'}
                </Text>
              );
            }
            return (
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
            );
          }}
        </QueryState>
      ) : null}
    </Tile>
  );
}
