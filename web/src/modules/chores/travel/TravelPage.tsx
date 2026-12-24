import { IconPencil, IconTrash } from '@tabler/icons-react';
import { Group, SimpleGrid, Stack } from '@mantine/core';
import { useState } from 'react';
import { Page, useFamily, useNow } from '@/shared/board';
import { Button, ConfirmDialog, IconButton, ListRow, RowList, Text, Tile } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { daySpan } from '@/lib/dates';
import type { ChoreTrip } from '@/lib/wire';
import { useChoreTrips } from '../api/useChoreTrips';
import { useRemoveChoreTrip } from '../api/useChoreTripEdits';
import { TripDialog } from './TripDialog';
import { awayThisYear, jobsWords, splitTrips, whenWords } from './tripWords';

/**
Travel: who is away and what happens to their jobs. For a parent; the server sends it to no one else.
*/
export function TravelPage() {
  const { today } = useNow();
  const year = today.slice(0, 4);
  const trips = useChoreTrips(`${year}-01-01`);
  const { people } = useFamily();
  const remove = useRemoveChoreTrip();
  const [editing, setEditing] = useState<ChoreTrip | 'new'>();
  const [removing, setRemoving] = useState<ChoreTrip>();
  const nameOf = (id: number | undefined) =>
    id === undefined ? 'Everyone' : (people.find((person) => person.id === id)?.name ?? 'Someone');
  const titleOf = (trip: ChoreTrip) =>
    trip.title === undefined || trip.title === ''
      ? nameOf(trip.personId)
      : `${nameOf(trip.personId)}, ${trip.title}`;

  return (
    <Page
      actions={
        <Button
          onClick={() => {
            setEditing('new');
          }}
        >
          Add a trip
        </Button>
      }
    >
      <QueryState query={trips} errorTitle="Could not load the trips">
        {({ trips: all }) => {
          const { coming, past } = splitTrips(all, today);
          const away = awayThisYear(all, year);
          const rows = (list: readonly ChoreTrip[], isPast: boolean) => (
            <RowList label={isPast ? 'Last trips' : 'Trips coming up'} isRuled>
              {list.map((trip) => (
                <ListRow
                  key={trip.id}
                  name={titleOf(trip)}
                  detail={`${daySpan(trip.firstDay, trip.lastDay)}. ${jobsWords(trip)}`}
                  value={
                    <Group gap="xs" wrap="nowrap">
                      {isPast ? null : <Text tone="quiet">{whenWords(trip, today)}</Text>}
                      <IconButton
                        kind="soft"
                        isTouchSized
                        icon={IconPencil}
                        label={`Change ${titleOf(trip)}`}
                        onClick={() => {
                          setEditing(trip);
                        }}
                      />
                      <IconButton
                        kind="soft-danger"
                        isTouchSized
                        icon={IconTrash}
                        label={`Remove ${titleOf(trip)}`}
                        onClick={() => {
                          setRemoving(trip);
                        }}
                      />
                    </Group>
                  }
                />
              ))}
            </RowList>
          );
          return (
            <SimpleGrid cols={{ base: 1, md: 2 }} spacing="lg" style={{ alignItems: 'start' }}>
              <Tile label="Trips coming up" h="auto">
                {coming.length === 0 ? (
                  <Text tone="quiet">No trips coming up</Text>
                ) : (
                  rows(coming, false)
                )}
              </Tile>
              <Stack gap="lg">
                {past.length === 0 ? null : (
                  <Tile label="Last trips" h="auto">
                    {rows(past, true)}
                  </Tile>
                )}
                <Tile label="Away this year" h="auto">
                  {away.length === 0 ? (
                    <Text tone="quiet">No one has been away</Text>
                  ) : (
                    <RowList label="Days away this year">
                      {away.map(({ personId, days }) => (
                        <ListRow
                          key={personId}
                          name={nameOf(personId)}
                          value={<Text>{`${String(days)} ${days === 1 ? 'day' : 'days'}`}</Text>}
                        />
                      ))}
                    </RowList>
                  )}
                </Tile>
              </Stack>
            </SimpleGrid>
          );
        }}
      </QueryState>
      <TripDialog
        opened={editing !== undefined}
        trip={editing === 'new' ? undefined : editing}
        onClose={() => {
          setEditing(undefined);
        }}
      />
      <ConfirmDialog
        opened={removing !== undefined}
        title={removing === undefined ? '' : `Remove ${titleOf(removing)}?`}
        confirmLabel="Remove"
        onConfirm={async () => {
          if (removing !== undefined) await remove.mutateAsync(removing.id);
        }}
        onClose={() => {
          setRemoving(undefined);
        }}
      >
        Its jobs go back to who had them.
      </ConfirmDialog>
    </Page>
  );
}
