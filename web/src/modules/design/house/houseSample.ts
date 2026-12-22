/**
Sample content for the House mockup. Stands in for Home Assistant, which is
not connected yet. No real family data.
*/

/**
One thing the glance checks.
*/
export interface Check {
  id: string;
  /**
  The words when it is fine: "Doors locked".
  */
  fine: string;
  /**
  The words when it is not: "Back door unlocked".
  */
  notFine: string;
  isFine: boolean;
}

/**
The three checks, with the house all fine.
*/
export const allFine: readonly Check[] = [
  { id: 'doors', fine: 'Doors locked', notFine: 'Back door unlocked', isFine: true },
  { id: 'garage', fine: 'Garage shut', notFine: 'Garage open', isFine: true },
  { id: 'left-on', fine: 'Nothing left on', notFine: '3 lights on downstairs', isFine: true },
];

/**
The same checks with a door unlocked, the garage open and the stove not on.
*/
export const notFine: readonly Check[] = [
  { id: 'doors', fine: 'Doors locked', notFine: 'Back door unlocked', isFine: false },
  { id: 'garage', fine: 'Garage shut', notFine: 'Garage open for 40 minutes', isFine: false },
  { id: 'left-on', fine: 'Nothing left on', notFine: 'Nothing left on', isFine: true },
];

export const sampleRoomLights = [
  {
    room: 'Kitchen',
    lights: [
      { name: 'Ceiling', isOn: true },
      { name: 'Over the sink', isOn: true },
      { name: 'Under the cabinets', isOn: false },
    ],
  },
  {
    room: 'Living room',
    lights: [
      { name: 'Ceiling', isOn: true },
      { name: 'Floor lamp', isOn: true },
      { name: 'Reading lamp', isOn: false },
    ],
  },
  {
    room: 'Hall',
    lights: [
      { name: 'Ceiling', isOn: false },
      { name: 'Stairs', isOn: false },
    ],
  },
  {
    room: "Boys' room",
    lights: [
      { name: 'Ceiling', isOn: false },
      { name: 'Bedside', isOn: false },
    ],
  },
] as const;

export const sampleScenes = ['Movie night', 'Bedtime', 'Good morning', 'Everything off'] as const;

export const sampleSpeakers = [
  { room: 'Kitchen', track: 'Jingle Bell Rock', isPlaying: true },
  { room: 'Living room', track: 'Nothing playing', isPlaying: false },
  { room: "Boys' room", track: 'Nothing playing', isPlaying: false },
] as const;

export const sampleCameras = ['Front door', 'Driveway', 'Back yard', 'Playroom'] as const;
