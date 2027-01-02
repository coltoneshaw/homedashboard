import { Stack, Switch } from '@mantine/core';
import type { HouseVacuumMapChoice, HouseVacuumRoomChoice } from '@/lib/wire';
import { SectionHeader } from '@/shared/admin';
import { DataTable, Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import {
  useClearVacuumMap,
  useHouseThings,
  usePickVacuumMap,
  useSetVacuumRooms,
  useVacuumRooms,
} from './useHouseThings';

function OneVacuum({ id, name }: { id: string; name: string }) {
  const rooms = useVacuumRooms(id);
  const set = useSetVacuumRooms();
  const pick = usePickVacuumMap();
  const clear = useClearVacuumMap();
  const failure = set.error ?? pick.error ?? clear.error;
  const isBusy = set.isPending || pick.isPending || clear.isPending;
  return (
    <Stack gap="xs">
      <Text kind="strong">{name}</Text>
      <QueryState query={rooms} errorTitle="Could not load the rooms">
        {(answer) => (
          <Stack gap="md">
            {answer.canCleanRooms ? (
              <DataTable
                columns={[
                  {
                    header: 'Room',
                    isRowHeader: true,
                    cell: (room: HouseVacuumRoomChoice) => room.name,
                  },
                  {
                    header: 'Cleans it',
                    cell: (room: HouseVacuumRoomChoice) => (
                      <Switch
                        aria-label={`Clean ${room.name}: ${name}`}
                        checked={room.isCleaned}
                        disabled={isBusy}
                        onChange={(event) => {
                          const isOn = event.currentTarget.checked;
                          const on = answer.rooms
                            .filter((each) => (each.id === room.id ? isOn : each.isCleaned))
                            .map((each) => each.id);
                          set.mutate({ id, roomIds: on });
                        }}
                      />
                    ),
                  },
                ]}
                rows={answer.rooms}
                rowKey={(room) => room.id}
                minWidth={420}
                empty="No rooms from Home Assistant yet"
              />
            ) : (
              <Text tone="quiet">It does not clean by room.</Text>
            )}
            {answer.cameras.length > 0 ? (
              <DataTable
                columns={[
                  {
                    header: 'Camera',
                    isRowHeader: true,
                    cell: (camera: HouseVacuumMapChoice) => camera.name,
                  },
                  {
                    header: 'Its map',
                    cell: (camera: HouseVacuumMapChoice) => (
                      <Switch
                        aria-label={`Map: ${camera.name}: ${name}`}
                        checked={camera.isMap}
                        disabled={isBusy}
                        onChange={(event) => {
                          const isOn = event.currentTarget.checked;
                          if (isOn) pick.mutate({ id, cameraId: camera.id });
                          else clear.mutate(id);
                        }}
                      />
                    ),
                  },
                ]}
                rows={answer.cameras}
                rowKey={(camera) => camera.id}
                minWidth={420}
                empty="No cameras"
              />
            ) : null}
            {failure ? (
              <Text size="sm" tone="attention" role="alert">
                {failure.message}
              </Text>
            ) : null}
          </Stack>
        )}
      </QueryState>
    </Stack>
  );
}

/**
Admin, House: which rooms each vacuum offers on its Rooms button, and which
camera is its map. A parent ticks them; a vacuum with no room ticked has no
Rooms button, and one with no map camera shows chips only.
*/
export function VacuumRoomsAdmin() {
  const things = useHouseThings();
  return (
    <Stack gap="md">
      <SectionHeader
        title="Vacuum rooms"
        about="Which rooms a vacuum offers on its Rooms button, and which camera is its map."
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
