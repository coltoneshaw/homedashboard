/**
The seed family, by name, for tests that are about one particular person.
*/
import type { Person } from '@/lib/wire';
import { personList } from './wireFixtures';

function seedPerson(name: string): Person {
  const found = personList().people.find((person) => person.name === name);
  if (found === undefined) throw new Error(`no seed person called ${name}`);
  return found;
}

export const colton = seedPerson('Colton');
export const haley = seedPerson('Haley');
export const philip = seedPerson('Philip');
export const winston = seedPerson('Winston');

/**
Colton, Haley, Philip and Winston, in sort order.
*/
export const seedPeople: Person[] = [colton, haley, philip, winston];
