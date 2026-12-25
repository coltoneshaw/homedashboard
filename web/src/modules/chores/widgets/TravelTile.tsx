import { Stack } from '@mantine/core';
import { Link } from 'react-router';
import { useCanOpen, useFamily, useNow, WidgetTile } from '@/shared/board';
import { Notice, Text, TextLink, Title } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { daySpan } from '@/lib/dates';
import { useChoreTrips } from '../api/useChoreTrips';
import { splitTrips, whenWords } from '../travel/tripWords';

/**
The next trip and the way to all of them. A parent's tile: the server sends trips to no one else.
*/
export function TravelTile() {
  const { today } = useNow();
  const trips = useChoreTrips(today);
  const { people } = useFamily();
  const canOpen = useCanOpen('/chores/travel');
  return (
    <WidgetTile label="Travel" owner="family">
      <QueryState query={trips} errorTitle="Could not load the trips">
        {({ trips: all }) => {
          const [next] = splitTrips(all, today).coming;
          const who =
            next?.personId === undefined
              ? 'Everyone'
              : (people.find((person) => person.id === next.personId)?.name ?? 'Someone');
          return (
            <Stack gap="xs">
              {next === undefined ? (
                <Notice kind="empty" title="No trips coming up" />
              ) : (
                <>
                  <Title order={3} isHeading={false}>
                    {next.title ? `${who}, ${next.title}` : who}
                  </Title>
                  <Text>{daySpan(next.firstDay, next.lastDay)}</Text>
                  <Text tone="quiet">{whenWords(next, today)}</Text>
                </>
              )}
              {canOpen ? (
                <TextLink component={Link} to="/chores/travel">
                  All trips
                </TextLink>
              ) : null}
            </Stack>
          );
        }}
      </QueryState>
    </WidgetTile>
  );
}

/**
The tile with a made-up trip, for the gallery: nothing is asked of the server.
*/
export function TravelPreview() {
  return (
    <WidgetTile label="Travel" owner="family">
      <Stack gap="xs">
        <Title order={3} isHeading={false}>
          Alex, Denver
        </Title>
        <Text>December 28 to 31</Text>
        <Text tone="quiet">In 6 days</Text>
        <Text>All trips</Text>
      </Stack>
    </WidgetTile>
  );
}
