import type { HouseLight } from '@/lib/wire';

interface Room {
  id: string;
  name: string;
  lights: readonly HouseLight[];
}

/**
The lights grouped by room, in the order the server sent them: a room is
where its first light is.
*/
export function roomsOf(lights: readonly HouseLight[]): readonly Room[] {
  const rooms: { id: string; name: string; lights: HouseLight[] }[] = [];
  for (const light of lights) {
    const known = rooms.find((room) => room.id === light.roomId);
    if (known) {
      known.lights.push(light);
    } else {
      rooms.push({ id: light.roomId, name: light.room, lights: [light] });
    }
  }
  return rooms;
}
