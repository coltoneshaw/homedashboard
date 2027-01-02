import { Stack, Switch } from '@mantine/core';
import { SectionHeader } from '@/shared/admin';
import { Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useHouseThings, useSetVacuumRooms, useVacuumRooms } from './useHouseThings';

function OneVacuum({ id, name }: { id: string; name: string }) {
  const rooms = useVacuumRooms(id);
  const set = useSetVacuumRooms();
  return (
    <Stack gap="xs">
      <Text kind="strong">{name}</Text>
      <QueryState query={rooms} errorTitle="Could not load the rooms">
        {(answer) =>
          answer.canCleanRooms ? (
            <Stack gap="xs">
              {answer.rooms.map((room) => (
                <Switch
                  key={room.id}
                  label={room.name}
                  aria-label={`Clean ${room.name}: ${name}`}
                  checked={room.isCleaned}
                  disabled={set.isPending}
                  onChange={(event) => {
                    const isOn = event.currentTarget.checked;
                    const on = answer.rooms
                      .filter((each) => (each.id === room.id ? isOn : each.isCleaned))
                      .map((each) => each.id);
                    set.mutate({ id, roomIds: on });
                  }}
                />
              ))}
              {set.error ? (
                <Text size="sm" tone="attention" role="alert">
                  {set.error.message}
                </Text>
              ) : null}
            </Stack>
          ) : (
            <Text tone="quiet">It does not clean by room.</Text>
          )
        }
      </QueryState>
    </Stack>
  );
}

/**
Admin, House: which rooms each vacuum offers on its Rooms button. A parent
ticks them; a vacuum with none ticked has no Rooms button.
*/
export function VacuumRoomsAdmin() {
  const things = useHouseThings();
  return (
    <Stack gap="md">
      <SectionHeader
        title="Vacuum rooms"
        about="Which rooms a vacuum offers on its Rooms button."
      />
      <QueryState query={things} errorTitle="Could not load the house">
        {(list) => {
          const vacuums = list.filter((thing) => thing.kind === 'vacuum' && !thing.isGone);
          return vacuums.length === 0 ? (
            <Text tone="quiet">No vacuum from Home Assistant yet</Text>
          ) : (
            vacuums.map((vacuum) => <OneVacuum key={vacuum.id} id={vacuum.id} name={vacuum.name} />)
          );
        }}
      </QueryState>
    </Stack>
  );
}
