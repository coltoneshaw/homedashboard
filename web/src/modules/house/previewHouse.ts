import type { House } from '@/lib/wire';
import type { HouseActions } from './useHouseActions';

/**
A made-up house for the gallery a parent adds tiles from. It is never
sent anywhere and never mixed with the family's own.
*/
export const previewHouse: House = {
  isConnected: true,
  lights: [
    { id: 'a', name: 'Ceiling', room: 'Kitchen', roomId: 'kitchen', isOn: true, needsPin: false },
    { id: 'b', name: 'Lamp', room: 'Living room', roomId: 'living', isOn: true, needsPin: false },
    { id: 'c', name: 'Ceiling', room: 'Hall', roomId: 'hall', isOn: false, needsPin: false },
  ],
  scenes: [
    { id: 'movie', name: 'Movie night', needsPin: false },
    { id: 'bed', name: 'Bedtime', needsPin: true },
  ],
  speakers: [
    {
      id: 's',
      name: 'Kitchen speaker',
      room: 'Kitchen',
      isPlaying: true,
      track: 'Morning songs',
      artist: 'The band',
      volume: 40,
      needsPin: false,
    },
  ],
  cameras: [
    { id: 'c1', name: 'Driveway' },
    { id: 'c2', name: 'Back yard' },
  ],
  vacuums: [
    {
      id: 'v',
      name: 'Robot vacuum',
      state: 'docked',
      batteryPercent: 80,
      needsPin: false,
      rooms: [
        { id: 'kitchen', name: 'Kitchen' },
        { id: 'hall', name: 'Hall' },
      ],
      hasMap: false,
    },
  ],
  switches: [
    {
      id: 'p',
      name: 'Coffee plug',
      room: 'Kitchen',
      roomId: 'kitchen',
      isOn: true,
      needsPin: true,
    },
  ],
  sensors: [
    {
      id: 'k',
      name: 'Kitchen temperature',
      room: 'Kitchen',
      roomId: 'kitchen',
      what: 'temperature',
      value: '70',
      unit: '°F',
    },
  ],
  signals: {
    doors: [{ id: 'd', name: 'Front door', isLocked: true, needsPin: true }],
    garage: { id: 'g', isOpen: false, needsPin: true },
    thermostat: { id: 't', current: 68, target: 69, min: 50, max: 90, needsPin: true },
    lightsLeftOn: 0,
  },
  laundry: { isWasherWaiting: false, isDryerRunning: false },
  bins: { areOut: false },
  isMoreForParents: false,
};

/**
The actions of a tile in the gallery: it changes nothing.
*/
export const previewActions: HouseActions = {
  isBusy: false,
  refusal: undefined,
  setLight: () => undefined,
  setRoom: () => undefined,
  setSwitch: () => undefined,
  runScene: () => undefined,
  changeSpeaker: () => undefined,
  setDoor: () => undefined,
  setGarage: () => undefined,
  runVacuum: () => undefined,
  cleanVacuumRooms: () => undefined,
  setHeat: () => undefined,
};
