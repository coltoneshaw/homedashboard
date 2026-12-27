import { Box, Group, Stack, UnstyledButton } from '@mantine/core';
import { useState } from 'react';
import type { Film, Friday } from '@/lib/wire';
import { OffBoard, useAskWho, useFamily, useOpenSheet } from '@/shared/board';
import { Button, Dialog, FailCallout, Notice, PersonAvatar, Text, Tile, Title } from '@/shared/ds';
import type { TileSize } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { FilmPoster } from './FilmPoster';
import { posterUrl } from './posterUrl';
import { ageWords, runtimeWords } from './filmWords';
import { PICKER_PAGE, useFriday, useFridayFilms, usePickFriday } from './useFriday';

const FILM = 'movies.film';

/**
The film for Friday's family movie night, and changing it. When a film is
picked that this reader may not see, the tile says one is picked and no more.
One row high (2x1), and two rows high where the tile is wide (2x2, 3x2), the
poster takes the tile's height and the words sit beside it. One column wide
(1x2), the poster takes the room above the words. In the poster look, a film
with a poster fills the whole tile with it, the words at its foot, and pressing
the tile opens it; a poster that does not load draws the plain look.
*/
export function FridayTile({ size }: { size: TileSize }) {
  return <FridayLook size={size} isPlain={false} />;
}

/**
The film for Friday in the plain look: the words and a small poster, never
the poster across the whole tile.
*/
export function PlainFridayTile({ size }: { size: TileSize }) {
  return <FridayLook size={size} isPlain />;
}

function FridayLook({ size, isPlain }: { size: TileSize; isPlain: boolean }) {
  const query = useFriday();
  const { open } = useOpenSheet();
  const [isPicking, setIsPicking] = useState(false);
  const film = query.data?.film;
  const [failed, setFailed] = useState<string>();
  const promised =
    !isPlain && film?.posterVersion ? posterUrl(film.id, film.posterVersion) : undefined;
  // A poster the server promised but cannot send draws the plain look.
  const picture = promised === failed ? undefined : promised;
  const onPick = () => {
    setIsPicking(true);
  };
  return (
    <>
      <Tile
        label="Family movie night"
        hint={size.startsWith('1x') ? 'Friday' : 'This Friday'}
        tone="sun"
        isRaised
        {...(film && picture
          ? {
              picture,
              onPictureFail: () => {
                setFailed(picture);
              },
              onPress: () => {
                open(FILM, String(film.id));
              },
              pressLabel: `Open ${film.title}`,
            }
          : {})}
      >
        <QueryState query={query} errorTitle="Could not load Friday's film">
          {(friday) =>
            picture && friday.film ? (
              <PictureBody
                friday={friday}
                film={friday.film}
                shape={shapeOf(size)}
                onPick={onPick}
              />
            ) : (
              <FridayBody friday={friday} shape={shapeOf(size)} onPick={onPick} />
            )
          }
        </QueryState>
      </Tile>
      <OffBoard>
        {isPicking ? (
          <FridayPicker
            onClose={() => {
              setIsPicking(false);
            }}
          />
        ) : null}
      </OffBoard>
    </>
  );
}

type Shape = 'row' | 'column' | 'tall';

// One row high; one column wide; or two rows high with room for words beside.
function shapeOf(size: TileSize): Shape {
  if (size.endsWith('x1')) return 'row';
  return size.startsWith('1x') ? 'column' : 'tall';
}

/**
The words over a poster that fills the tile: the title, its age and length, who
picked it and the change.
*/
function PictureBody({
  friday,
  film,
  shape,
  onPick,
}: {
  friday: Friday;
  film: Film;
  shape: Shape;
  onPick: () => void;
}) {
  const { people } = useFamily();
  const by =
    friday.pickedBy === undefined ? undefined : people.find((p) => p.id === friday.pickedBy);
  return (
    <Stack gap="xs" miw={0}>
      <Title order={shape === 'tall' ? 2 : 3} lineClamp={2}>
        {film.title}
      </Title>
      <Text size="sm">{filmLine(film)}</Text>
      {shape === 'row' || !by ? null : (
        <Group gap="xs" wrap="nowrap" miw={0}>
          <PersonAvatar name={by.name} color={by.color} size="sm" />
          <Text size="sm" tone="quiet" truncate>{`${by.name} picked it`}</Text>
        </Group>
      )}
      <Box>
        {/* The family's own button: it stands out on the dark shade where the plain one would not. */}
        <Button kind="family" onClick={onPick}>
          Change the film
        </Button>
      </Box>
    </Stack>
  );
}

function FridayBody({
  friday,
  shape,
  onPick,
}: {
  friday: Friday;
  shape: Shape;
  onPick: () => void;
}) {
  const { open } = useOpenSheet();
  const { people } = useFamily();
  const { film } = friday;
  if (!friday.isPicked) {
    return (
      <Stack gap="md" justify="center" flex={1}>
        <Title order={2}>No film picked yet</Title>
        <Box>
          <Button onClick={onPick}>Pick a film</Button>
        </Box>
      </Stack>
    );
  }
  if (!film) {
    return (
      <Stack gap="md" justify="center" flex={1}>
        <Title order={2}>A film is picked</Title>
        <Box>
          <Button onClick={onPick}>Change the film</Button>
        </Box>
      </Stack>
    );
  }
  const by =
    friday.pickedBy === undefined ? undefined : people.find((p) => p.id === friday.pickedBy);
  const poster = (
    <UnstyledButton
      w="100%"
      aria-label={`Open ${film.title}`}
      onClick={() => {
        open(FILM, String(film.id));
      }}
    >
      <FilmPoster id={film.id} title={film.title} version={film.posterVersion} />
    </UnstyledButton>
  );
  const picked = by ? (
    <Group gap="xs" wrap="nowrap" miw={0}>
      <PersonAvatar name={by.name} color={by.color} size="sm" />
      <Text size="sm" tone="quiet" truncate>{`${by.name} picked it`}</Text>
    </Group>
  ) : null;
  const title = (
    <UnstyledButton
      ta="start"
      onClick={() => {
        open(FILM, String(film.id));
      }}
    >
      {/* A long title clamps to two lines; the film's sheet has it whole. */}
      <Title order={shape === 'tall' ? 2 : 3} lineClamp={2} isWholeOnTap>
        {film.title}
      </Title>
    </UnstyledButton>
  );
  const change = (
    <Box>
      <Button onClick={onPick}>Change the film</Button>
    </Box>
  );
  if (shape === 'column') {
    return (
      <Stack gap="sm" flex={1} mih={0}>
        {/* The poster takes the room the words leave, at its own 2 to 3 shape. */}
        <Box flex="1 1 0" mih={0} style={{ display: 'flex', justifyContent: 'center' }}>
          <Box h="100%" maw="100%" style={{ aspectRatio: '2 / 3' }}>
            {poster}
          </Box>
        </Box>
        <Stack gap="xs" miw={0}>
          {title}
          <Text size="sm">{filmLine(film)}</Text>
          {picked}
          {change}
        </Stack>
      </Stack>
    );
  }
  return (
    <Group gap="md" wrap="nowrap" align="stretch" flex={1} mih={0}>
      {/* As tall as the tile, as wide as a 2 to 3 poster of that height, and never
      so wide that the words beside it lose room for Change the film. */}
      <Box
        h="100%"
        maw={
          shape === 'row'
            ? 'min(40%, calc(100% - var(--mantine-spacing-xl) * 9))'
            : 'calc(100% - var(--mantine-spacing-xl) * 9)'
        }
        miw={0}
        style={{ aspectRatio: '2 / 3', flex: 'none' }}
      >
        {poster}
      </Box>
      <Stack gap={shape === 'row' ? 'xs' : 'sm'} justify="center" flex={1} miw={0}>
        {title}
        <Text size={shape === 'row' ? 'sm' : 'md'}>{filmLine(film)}</Text>
        {shape === 'row' ? null : picked}
        {change}
      </Stack>
    </Group>
  );
}

function filmLine(film: Pick<Film, 'age' | 'runtimeMin'>): string {
  return film.runtimeMin
    ? `${ageWords[film.age]} · ${runtimeWords(film.runtimeMin)}`
    : ageWords[film.age];
}

/**
The films a Friday pick accepts, as big rows. Picking asks who first at a bare
wall; a refusal shows in the server's own words.
*/
function FridayPicker({ onClose }: { onClose: () => void }) {
  const [limit, setLimit] = useState(PICKER_PAGE);
  const { query, hasMore } = useFridayFilms(limit);
  const pick = usePickFriday();
  const who = useAskWho('pick the film');
  return (
    <>
      <Dialog opened onClose={onClose} title="Pick a film for Friday" size="80%" centered>
        <Stack gap="md">
          <FailCallout error={pick.error} />
          <QueryState query={query} errorTitle="Could not load the films">
            {({ films }) =>
              films.length === 0 ? (
                <Notice kind="empty" title="Nothing is ready for Friday yet" />
              ) : (
                <Stack gap="sm" component="ul" p={0} m={0} style={{ listStyle: 'none' }}>
                  {films.map((film) => (
                    <li key={film.id}>
                      <PickRow
                        film={film}
                        isBusy={pick.isPending}
                        onPress={() => {
                          pick.reset();
                          who.ask((personId) => {
                            pick.mutate({ filmId: film.id, personId }, { onSuccess: onClose });
                          });
                        }}
                      />
                    </li>
                  ))}
                </Stack>
              )
            }
          </QueryState>
          {hasMore ? (
            <Box>
              <Button
                kind="quiet"
                onClick={() => {
                  setLimit((now) => now + PICKER_PAGE);
                }}
              >
                Show more
              </Button>
            </Box>
          ) : null}
          <Box>
            <Button kind="quiet" onClick={onClose}>
              Close
            </Button>
          </Box>
        </Stack>
      </Dialog>
      {who.dialog}
    </>
  );
}

function PickRow({ film, isBusy, onPress }: { film: Film; isBusy: boolean; onPress: () => void }) {
  return (
    <UnstyledButton
      w="100%"
      mih="var(--wall-touch)"
      aria-label={film.title}
      disabled={isBusy}
      onClick={onPress}
    >
      <Group gap="md" wrap="nowrap">
        <Box w="calc(var(--mantine-spacing-xl) * 2)" style={{ flex: 'none' }}>
          <FilmPoster id={film.id} title={film.title} version={film.posterVersion} isThumb />
        </Box>
        <Stack gap={0} miw={0} flex={1}>
          <Text kind="strong">{film.title}</Text>
          <Text size="sm" tone="quiet">
            {film.isFriday ? `${filmLine(film)} · Friday` : filmLine(film)}
          </Text>
        </Stack>
      </Group>
    </UnstyledButton>
  );
}

/**
The gallery's drawing of the tile: a made-up film and the button. It shares
nothing with the live tile.
*/
export function FridayPreview() {
  return (
    <Tile label="Family movie night" hint="This Friday" tone="sun" isRaised>
      <Stack gap="sm" justify="center" flex={1}>
        <Title order={2}>The Night Kite</Title>
        <Text>For everyone · 1 hr 32 min</Text>
        <Box>
          <Button>Change the film</Button>
        </Box>
      </Stack>
    </Tile>
  );
}
