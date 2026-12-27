import { Box, Group, Stack, TextInput, UnstyledButton } from '@mantine/core';
import { IconSearch, IconX } from '@tabler/icons-react';
import { useRef, useState } from 'react';
import { useOpenSheet } from '@/shared/board';
import type { WidgetProperties } from '@/shared/board';
import { Button, Callout, FitList, Icon, IconButton, Text, Tile } from '@/shared/ds';
import type { Film } from '@/lib/wire';
import { countOf } from '@/lib/words';
import { QueryState } from '@/shared/ui/QueryState';
import { AskButton } from './AskButton';
import { FilmPoster } from './FilmPoster';
import { stateWord } from './filmState';
import { yearOf } from './filmWords';
import { FILM_SHEET, searchSubject, SHELF_SHEET } from './sheets';
import { MOST_LETTERS, useFilmSearch } from './useFilmSearch';

/**
One found film as a row: a small poster, its name, and a quiet line with its
year and, when it has been asked for, where it stands. The whole row opens the
film sheet.
*/
function SearchRow({ film }: { film: Film }) {
  const { open } = useOpenSheet();
  const year = yearOf(film);
  const line = [year, stateWord(film.state)].filter(Boolean).join(' · ');
  return (
    <Stack gap="xs">
      <UnstyledButton
        w="100%"
        aria-label={film.title}
        onClick={() => {
          open(FILM_SHEET, String(film.id));
        }}
      >
        <Group gap="md" wrap="nowrap">
          <Box w="2.5em" style={{ flex: 'none' }}>
            <FilmPoster id={film.id} title={film.title} version={film.posterVersion} isThumb />
          </Box>
          <Stack gap={0} style={{ minWidth: 0 }}>
            <Text kind="strong" lineClamp={2}>
              {film.title}
            </Text>
            {line ? (
              <Text size="sm" tone="quiet">
                {line}
              </Text>
            ) : null}
          </Stack>
        </Group>
      </UnstyledButton>
      <AskButton film={film} size="sm" />
    </Stack>
  );
}

/**
The search box in its tile, and under it the films the server finds for what
is typed.
*/
export function SearchTile({ size }: WidgetProperties<Record<string, never>>) {
  const isRow = size === '2x1';
  const [typed, setTyped] = useState('');
  const box = useRef<HTMLInputElement>(null);
  const { query, isSearching, isLoading, searched, heldSentence } = useFilmSearch(typed);
  const { open } = useOpenSheet();
  const hasAnswer = query.data !== undefined || (query.isError && !heldSentence);
  return (
    <Tile label="Search for a film">
      <TextInput
        ref={box}
        size="lg"
        aria-label="Search for a film"
        placeholder="Film name"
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
        onKeyDown={(event) => {
          if (isRow && event.key === 'Enter' && typed.trim() !== '') {
            open(SHELF_SHEET, searchSubject(typed.trim()));
          }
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
            if (isRow) {
              // A row has no room for results: they open in the shelf sheet.
              return (
                <Group>
                  <Button
                    kind="primary"
                    onClick={() => {
                      open(SHELF_SHEET, searchSubject(searched));
                    }}
                  >
                    {`Show ${countOf(films.length, 'film')}`}
                  </Button>
                </Group>
              );
            }
            return (
              <FitList
                label="Search results"
                noun="films"
                items={films}
                keyOf={(film) => String(film.id)}
                signature={films.map((film) => `${film.id}:${film.state}`).join(',')}
                onMore={() => {
                  open(SHELF_SHEET, searchSubject(searched));
                }}
              >
                {(film) => <SearchRow film={film} />}
              </FitList>
            );
          }}
        </QueryState>
      ) : null}
    </Tile>
  );
}

/**
A search box for a tile's head: type a film's name and press Enter, and the
results open in the shelf sheet.
*/
export function HeadSearch() {
  const [typed, setTyped] = useState('');
  const { open } = useOpenSheet();
  const search = () => {
    const text = typed.trim();
    if (text !== '') open(SHELF_SHEET, searchSubject(text));
  };
  return (
    <TextInput
      size="sm"
      w="16em"
      aria-label="Search for a film"
      placeholder="Search for a film"
      maxLength={MOST_LETTERS}
      leftSection={<Icon of={IconSearch} />}
      value={typed}
      onChange={(event) => {
        setTyped(event.currentTarget.value);
      }}
      onKeyDown={(event) => {
        if (event.key === 'Enter') search();
      }}
    />
  );
}
