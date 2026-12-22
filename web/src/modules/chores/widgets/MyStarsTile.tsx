import { Group, Stack } from '@mantine/core';
import type { ChoresBoard, ChorePerson } from '@/lib/wire';
import type { TileSize } from '@/shared/ds';
import { Badge, PersonAvatar, personColours, Text, Tile, Title } from '@/shared/ds';
import { useFamily } from '@/shared/board';
import { QueryState } from '@/shared/ui/QueryState';
import { ordinal } from '../parts/ordinal';
import { above } from './mineJobs';
import { useMine, useTileSize } from './useMine';

interface ViewProperties {
  person: ChorePerson;
  /**
  Stars this week, always there when this runs: the race is hidden otherwise.
  */
  stars: number;
  /**
  The person just above in the race, by name, and how far.
  */
  ahead?: { name: string; behind: number };
  others: readonly { name: string; color: string; place?: number; stars: number }[];
}

function change(stars: number, last: number | undefined) {
  if (last === undefined) return undefined;
  const by = stars - last;
  return by === 0 ? 'Same as last week' : `${by > 0 ? 'Up' : 'Down'} ${Math.abs(by)} on last week`;
}

function sign(by: number) {
  return by > 0 ? `+${by}` : String(by);
}

function Headline({ person, stars, ahead }: ViewProperties) {
  return (
    <Stack gap={0}>
      <Group gap="sm" align="baseline" wrap="nowrap">
        <Title order={1}>{stars}</Title>
        <Title order={3}>★</Title>
        {person.place === undefined ? null : (
          <Text kind="strong">{`${ordinal(person.place)} this week`}</Text>
        )}
      </Group>
      {ahead ? <Text kind="strong">{`${ahead.behind} behind ${ahead.name}`}</Text> : null}
    </Stack>
  );
}

function Smallest(properties: ViewProperties) {
  const { person, stars } = properties;
  const last = person.starsLastWeek;
  const by = last === undefined ? undefined : stars - last;
  return (
    <>
      <Headline {...properties} />
      <Stack gap="xs" mt="auto">
        {last === undefined || by === undefined ? null : (
          <Group justify="space-between" wrap="nowrap">
            <Text>{`${last} ★ last week`}</Text>
            <Badge tone={by >= 0 ? 'good' : 'plain'}>{sign(by)}</Badge>
          </Group>
        )}
        {person.leftThisWeek > 0 ? (
          <Group justify="space-between" wrap="nowrap">
            <Text>{`${person.leftThisWeek} ${person.leftThisWeek === 1 ? 'job' : 'jobs'} left`}</Text>
            <Text kind="strong">{`up to ${person.leftStars} ★`}</Text>
          </Group>
        ) : null}
        {person.placeLastWeek === undefined ? null : (
          <Group justify="space-between" wrap="nowrap">
            <Text>Place last week</Text>
            <Text kind="strong">{ordinal(person.placeLastWeek)}</Text>
          </Group>
        )}
      </Stack>
    </>
  );
}

function Wide(properties: ViewProperties) {
  const { person, stars, ahead, others } = properties;
  const last = person.starsLastWeek;
  const words = change(stars, last);
  return (
    <Group align="stretch" gap="lg" wrap="nowrap" flex={1}>
      <Stack justify="space-between" flex={1} miw={0}>
        <Headline {...properties} />
        <Group gap="sm" wrap="wrap" align="flex-start">
          {others.map((other) => (
            <Stack key={other.name} gap={0} align="center">
              <PersonAvatar name={other.name} color={other.color} size="sm" />
              <Text size="sm" kind="strong">
                {other.place === undefined
                  ? other.stars
                  : `${ordinal(other.place)} · ${other.stars}`}
              </Text>
            </Stack>
          ))}
        </Group>
      </Stack>
      <Stack justify="space-between" flex={1} miw={0}>
        {last === undefined ? null : (
          <Group justify="space-between" wrap="nowrap" align="flex-start">
            <Stack gap={0}>
              <Text kind="strong">{`${last} stars last week`}</Text>
              {words ? (
                <Text size="sm" tone="quiet">
                  {words}
                </Text>
              ) : null}
            </Stack>
            <Badge tone={stars >= last ? 'good' : 'plain'}>{sign(stars - last)}</Badge>
          </Group>
        )}
        {person.leftThisWeek > 0 ? (
          <Group justify="space-between" wrap="nowrap" align="flex-start">
            <Stack gap={0}>
              <Text kind="strong">{`${person.leftThisWeek} ${person.leftThisWeek === 1 ? 'job' : 'jobs'} left this week`}</Text>
              <Text size="sm" tone="quiet">
                {ahead && person.leftStars > ahead.behind
                  ? `Up to ${person.leftStars} more: you could pass ${ahead.name}`
                  : `Up to ${person.leftStars} more`}
              </Text>
            </Stack>
            <Badge tone="family">{`${person.leftStars} ★`}</Badge>
          </Group>
        ) : null}
      </Stack>
    </Group>
  );
}

function JobsLeft({ person }: { person: ChorePerson }) {
  const left = person.leftThisWeek;
  return (
    <Stack gap="xs">
      <Group gap="sm" align="baseline" wrap="nowrap">
        <Title order={1}>{left}</Title>
        <Text kind="strong">{left === 1 ? 'job left this week' : 'jobs left this week'}</Text>
      </Group>
      {left > 0 ? <Text>{`Up to ${person.leftStars} ★ to earn`}</Text> : null}
    </Stack>
  );
}

function Body({ board, personId, size }: { board: ChoresBoard; personId: number; size: TileSize }) {
  const { people } = useFamily();
  const person = board.people.find((candidate) => candidate.personId === personId);
  if (!person) return <Text tone="quiet">No stars yet</Text>;
  const nameOf = (id: number) => people.find((who) => who.id === id);
  const stars = person.starsThisWeek;
  if (stars === undefined) {
    // The race is hidden from this reader: no stars, no place, only the jobs left.
    return <JobsLeft person={person} />;
  }
  const up = above(board.people, personId);
  const upName = up ? nameOf(up.personId)?.name : undefined;
  const others: ViewProperties['others'][number][] = [];
  for (const each of board.people) {
    const who = nameOf(each.personId);
    if (!who || each.starsThisWeek === undefined) continue;
    others.push({
      name: who.name,
      color: who.color,
      ...(each.place !== undefined && { place: each.place }),
      stars: each.starsThisWeek,
    });
  }
  const properties: ViewProperties = {
    person,
    stars,
    others,
    ...(up && upName && { ahead: { name: upName, behind: up.behind } }),
  };
  return size === '1x1' ? <Smallest {...properties} /> : <Wide {...properties} />;
}

/**
One person's stars this week and where they stand, as the server sends them: with no stars sent the tile says nothing of place.
*/
export function MyStarsTile() {
  const { query, personId, who, size } = useMine();
  return (
    <Tile label={who ? `${who.name}'s stars this week` : 'My stars this week'} name="My stars">
      <QueryState query={query} errorTitle="Could not load stars">
        {(board) =>
          personId === undefined ? (
            <Text tone="quiet">No stars yet</Text>
          ) : (
            <Body board={board} personId={personId} size={size} />
          )
        }
      </QueryState>
    </Tile>
  );
}

/**
The tile with made-up stars, for the gallery: nothing is asked of the server.
*/
export function MyStarsPreview() {
  const size = useTileSize();
  const person: ChorePerson = {
    personId: 0,
    starsThisWeek: 5,
    starsLastWeek: 3,
    place: 2,
    placeLastWeek: 3,
    doneSoFar: 4,
    dueSoFar: 7,
    leftThisWeek: 3,
    leftStars: 5,
    jobs: [],
  };
  const properties: ViewProperties = {
    person,
    stars: 5,
    ahead: { name: 'Alex', behind: 2 },
    others: [
      { name: 'Alex', color: personColours[0].value, place: 1, stars: 7 },
      { name: 'Me', color: personColours[1].value, place: 2, stars: 5 },
    ],
  };
  return (
    <Tile label="My stars this week" name="My stars">
      {size === '1x1' ? <Smallest {...properties} /> : <Wide {...properties} />}
    </Tile>
  );
}
