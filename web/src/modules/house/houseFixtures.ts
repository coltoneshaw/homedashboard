/**
Sample content for the House screen. It stands in for Home Assistant until
that is connected: rooms and their lights, scenes, speakers, cameras and the
state of the doors, the garage, the heating and the laundry.
*/

/**
One light in a room.
*/
export interface Light {
  id: string;
  name: string;
}

/**
A room and the lights in it.
*/
export interface Room {
  id: string;
  name: string;
  lights: readonly Light[];
}

/**
The rooms of the house, in the order they are shown.
*/
export const sampleRooms: readonly Room[] = [
  {
    id: 'kitchen',
    name: 'Kitchen',
    lights: [
      { id: 'kitchen-ceiling', name: 'Ceiling' },
      { id: 'kitchen-island', name: 'Island' },
      { id: 'kitchen-counter', name: 'Counter' },
    ],
  },
  {
    id: 'living',
    name: 'Living room',
    lights: [
      { id: 'living-ceiling', name: 'Ceiling' },
      { id: 'living-lamp', name: 'Lamp' },
      { id: 'living-tree', name: 'Christmas tree' },
    ],
  },
  {
    id: 'dining',
    name: 'Dining room',
    lights: [{ id: 'dining-table', name: 'Over the table' }],
  },
  {
    id: 'hall',
    name: 'Hall',
    lights: [
      { id: 'hall-ceiling', name: 'Ceiling' },
      { id: 'hall-stairs', name: 'Stairs' },
    ],
  },
  {
    id: 'boys',
    name: "Boys' room",
    lights: [
      { id: 'boys-ceiling', name: 'Ceiling' },
      { id: 'boys-night', name: 'Night light' },
    ],
  },
  {
    id: 'playroom',
    name: 'Playroom',
    lights: [
      { id: 'playroom-ceiling', name: 'Ceiling' },
      { id: 'playroom-lamp', name: 'Lamp' },
    ],
  },
  {
    id: 'main',
    name: 'Main bedroom',
    lights: [
      { id: 'main-ceiling', name: 'Ceiling' },
      { id: 'main-lamps', name: 'Bedside lamps' },
    ],
  },
  {
    id: 'porch',
    name: 'Porch',
    lights: [{ id: 'porch-light', name: 'Porch light' }],
  },
];

/**
Every light in the house.
*/
export const sampleLights: readonly Light[] = sampleRooms.flatMap((room) => room.lights);

/**
The lights that are on when the screen opens.
*/
export const sampleLightsOn: readonly string[] = [
  'kitchen-ceiling',
  'kitchen-island',
  'living-lamp',
  'living-tree',
  'hall-ceiling',
  'playroom-ceiling',
  'playroom-lamp',
];

/**
The scenes, by id.
*/
export type SceneId = 'movie' | 'bedtime' | 'morning' | 'off';

/**
A scene: one tap that sets the whole house.
*/
export interface Scene {
  id: SceneId;
  name: string;
  /**
  The lights left on; every other light goes off.
  */
  lightsOn: readonly string[];
  /**
  Stops every speaker.
  */
  isQuiet: boolean;
  /**
  Locks the doors and closes the garage.
  */
  isLockingUp: boolean;
}

/**
The four scenes on the wall.
*/
export const sampleScenes: readonly Scene[] = [
  {
    id: 'movie',
    name: 'Movie night',
    lightsOn: ['living-tree', 'hall-stairs'],
    isQuiet: true,
    isLockingUp: false,
  },
  {
    id: 'bedtime',
    name: 'Bedtime',
    lightsOn: ['boys-night', 'hall-stairs', 'main-lamps'],
    isQuiet: true,
    isLockingUp: true,
  },
  {
    id: 'morning',
    name: 'Good morning',
    lightsOn: [
      'kitchen-ceiling',
      'kitchen-island',
      'kitchen-counter',
      'dining-table',
      'hall-ceiling',
      'hall-stairs',
      'boys-ceiling',
      'living-tree',
    ],
    isQuiet: false,
    isLockingUp: false,
  },
  { id: 'off', name: 'Everything off', lightsOn: [], isQuiet: true, isLockingUp: false },
];

/**
A speaker and what is on it.
*/
export interface Speaker {
  id: string;
  room: string;
  track: string;
  artist: string;
  isPlaying: boolean;
  /**
  Zero to a hundred.
  */
  volume: number;
}

/**
The speakers when the screen opens.
*/
export const sampleSpeakers: readonly Speaker[] = [
  {
    id: 'kitchen',
    room: 'Kitchen',
    track: 'Jingle Bell Rock',
    artist: 'Bobby Helms',
    isPlaying: true,
    volume: 40,
  },
  {
    id: 'living',
    room: 'Living room',
    track: 'Linus and Lucy',
    artist: 'Vince Guaraldi Trio',
    isPlaying: false,
    volume: 30,
  },
  {
    id: 'boys',
    room: "Boys' room",
    track: 'Sleepy time stories',
    artist: 'Bedtime playlist',
    isPlaying: false,
    volume: 20,
  },
];

/**
The cameras, by name. No pictures until Home Assistant is connected.
*/
export const sampleCameras: readonly string[] = ['Front door', 'Driveway', 'Back yard', 'Playroom'];

/**
The state of the things a family checks on the way out or up to bed.
*/
export interface HouseSignals {
  isFrontLocked: boolean;
  isBackLocked: boolean;
  isGarageOpen: boolean;
  /**
  Degrees the heating is set to.
  */
  heatTo: number;
  /**
  The washer has finished and is waiting to be emptied.
  */
  isWasherWaiting: boolean;
  areBinsOut: boolean;
}

/**
Degrees inside right now.
*/
export const sampleInside = 68;

/**
The house when the screen opens: a door unlocked, the garage open and a wash waiting.
*/
export const sampleSignals: HouseSignals = {
  isFrontLocked: true,
  isBackLocked: false,
  isGarageOpen: true,
  heatTo: 70,
  isWasherWaiting: true,
  areBinsOut: false,
};
