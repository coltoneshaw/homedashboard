import { useQueryClient } from '@tanstack/react-query';
import { useChange } from '@/lib/useChange';
import type { House, HouseVacuumRun } from '@/lib/wire';
import { houseKeys } from './useHouse';

/**
Every change a House screen can make. Each answers with the house as it is
after, which is kept as the screen's own: nothing claims a light is on until
the server said so. `isBusy` is true while any change is on its way, so a
second tap sends nothing; `refusal` is the server's sentence when the last
one did not take.
*/
export function useHouseActions() {
  const client = useQueryClient();
  const after = (house: House) => {
    client.setQueryData(houseKeys.sub('state'), house);
  };
  const light = useChange(
    'PUT /house/lights/{id}',
    (given: { id: string; isOn: boolean }) => ({
      path: { id: given.id },
      body: { isOn: given.isOn },
    }),
    { after },
  );
  const room = useChange(
    'PUT /house/rooms/{id}/lights',
    (given: { id: string; isOn: boolean }) => ({
      path: { id: given.id },
      body: { isOn: given.isOn },
    }),
    { after },
  );
  const plug = useChange(
    'PUT /house/switches/{id}',
    (given: { id: string; isOn: boolean }) => ({
      path: { id: given.id },
      body: { isOn: given.isOn },
    }),
    { after },
  );
  const scene = useChange('POST /house/scenes/{id}/run', (id: string) => ({ path: { id } }), {
    after,
  });
  const speaker = useChange(
    'PUT /house/speakers/{id}',
    (given: { id: string; isPlaying?: boolean; volume?: number }) => ({
      path: { id: given.id },
      body: {
        ...(given.isPlaying !== undefined && { isPlaying: given.isPlaying }),
        ...(given.volume !== undefined && { volume: given.volume }),
      },
    }),
    { after },
  );
  const door = useChange(
    'PUT /house/doors/{id}',
    (given: { id: string; isLocked: boolean }) => ({
      path: { id: given.id },
      body: { isLocked: given.isLocked },
    }),
    { after },
  );
  const garage = useChange('PUT /house/garage', (isOpen: boolean) => ({ body: { isOpen } }), {
    after,
  });
  const thermostat = useChange(
    'PUT /house/thermostat',
    (target: number) => ({ body: { target } }),
    { after },
  );
  const vacuum = useChange(
    'POST /house/vacuums/{id}/run',
    (given: { id: string; action: HouseVacuumRun['action'] }) => ({
      path: { id: given.id },
      body: { action: given.action },
    }),
    { after },
  );
  const clean = useChange(
    'POST /house/vacuums/{id}/clean',
    (given: { id: string; roomIds: string[] }) => ({
      path: { id: given.id },
      body: { roomIds: given.roomIds },
    }),
    { after },
  );
  const all = [vacuum, clean, light, room, plug, scene, speaker, door, garage, thermostat];
  const resetOthers = (kept: (typeof all)[number]) => {
    for (const each of all) if (each !== kept) each.reset();
  };
  return {
    isBusy: all.some((each) => each.isPending),
    refusal: all.find((each) => each.isError)?.error.message,
    setLight: (id: string, isOn: boolean) => {
      resetOthers(light);
      light.mutate({ id, isOn });
    },
    setRoom: (id: string, isOn: boolean) => {
      resetOthers(room);
      room.mutate({ id, isOn });
    },
    setSwitch: (id: string, isOn: boolean) => {
      resetOthers(plug);
      plug.mutate({ id, isOn });
    },
    runScene: (id: string) => {
      resetOthers(scene);
      scene.mutate(id);
    },
    changeSpeaker: (id: string, change: { isPlaying?: boolean; volume?: number }) => {
      resetOthers(speaker);
      speaker.mutate({ id, ...change });
    },
    setDoor: (id: string, isLocked: boolean) => {
      resetOthers(door);
      door.mutate({ id, isLocked });
    },
    setGarage: (isOpen: boolean) => {
      resetOthers(garage);
      garage.mutate(isOpen);
    },
    runVacuum: (id: string, action: HouseVacuumRun['action']) => {
      resetOthers(vacuum);
      vacuum.mutate({ id, action });
    },
    cleanVacuumRooms: (id: string, roomIds: string[]) => {
      resetOthers(clean);
      clean.mutate({ id, roomIds });
    },
    setHeat: (target: number) => {
      resetOthers(thermostat);
      thermostat.mutate(target);
    },
  };
}

/**
What the House screens take to change the house: the parts of `useHouseActions`
a tile calls, and what it says.
*/
export type HouseActions = ReturnType<typeof useHouseActions>;
