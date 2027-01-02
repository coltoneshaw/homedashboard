import type { House, HouseSensor } from '@/lib/wire';

/**
What a room's sensors read, for the second line of its card.
*/
export interface RoomReading {
  temperature?: number;
  humidity?: number;
  /**
  Motion: true seen, false clear.
  */
  motion?: boolean;
}

function number(sensor: HouseSensor): number | undefined {
  if (sensor.value === undefined) return undefined;
  const value = Number(sensor.value);
  return Number.isFinite(value) ? Math.round(value) : undefined;
}

/**
The readings of one room: temperature, humidity and motion, from the sensors
that Home Assistant can reach. A sensor it cannot reach says nothing.
*/
export function readingOf(sensors: readonly HouseSensor[], roomId: string): RoomReading {
  const reading: RoomReading = {};
  for (const sensor of sensors) {
    if (sensor.roomId !== roomId || sensor.isUnreachable) continue;
    if (sensor.what === 'temperature') {
      const value = number(sensor);
      if (value !== undefined) reading.temperature = value;
    } else if (sensor.what === 'humidity') {
      const value = number(sensor);
      if (value !== undefined) reading.humidity = value;
    } else if (sensor.what === 'motion' && sensor.isOn !== undefined) {
      reading.motion = reading.motion === true || sensor.isOn;
    }
  }
  return reading;
}

function motionWords(isSeen: boolean): string {
  return isSeen ? 'Motion seen' : 'Motion clear';
}

/**
The words of a reading: "70° · 45% · Motion seen".
*/
export function readingWords(reading: RoomReading): string[] {
  return [
    reading.temperature === undefined ? '' : `${String(reading.temperature)}°`,
    reading.humidity === undefined ? '' : `${String(reading.humidity)}%`,
    reading.motion === undefined ? '' : motionWords(reading.motion),
  ].filter((word) => word !== '');
}

/**
A leak that is wet or smoke that is in the air: what Around the house shows
first, in coral.
*/
export function alarmsOf(house: House): HouseSensor[] {
  return house.sensors.filter(
    (sensor) =>
      (sensor.what === 'leak' || sensor.what === 'smoke') &&
      sensor.isOn === true &&
      !sensor.isUnreachable,
  );
}

/**
Whether a door's contact says open, joined to the lock of the same name.
Nothing when there is no such contact or it cannot be reached.
*/
export function contactOf(house: House, doorName: string): boolean | undefined {
  const name = doorName.toLowerCase();
  const contact = house.sensors.find(
    (sensor) =>
      (sensor.what === 'door' || sensor.what === 'window') &&
      sensor.name.toLowerCase() === name &&
      !sensor.isUnreachable &&
      sensor.isOn !== undefined,
  );
  return contact?.isOn;
}

/**
The sensors only the opened sheet shows: battery, power, light level and air.
*/
export function sheetSensors(house: House): HouseSensor[] {
  return house.sensors.filter((sensor) =>
    ['battery', 'power', 'light_level', 'air'].includes(sensor.what),
  );
}

const kinds: Record<string, string> = {
  battery: 'Battery',
  power: 'Power',
  light_level: 'Light level',
  air: 'Air',
};

/**
One sensor for the sheet: "Battery 80%".
*/
export function sensorWords(sensor: HouseSensor): string {
  if (sensor.isUnreachable) return 'Not reachable';
  const value = sensor.value === undefined ? '' : ` ${sensor.value}${sensor.unit ?? ''}`;
  return `${kinds[sensor.what] ?? sensor.what}${value}`;
}
