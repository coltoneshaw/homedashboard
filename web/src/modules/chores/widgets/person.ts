import { defineWidget } from '@/shared/board';
import { sampleChores } from '../choresFixtures';
import { PersonJobsTile } from './PersonJobsTile';

const PERSON_JOBS = 'chores.person';

const jobChoices = sampleChores.map((person) => ({
  id: `${PERSON_JOBS}:${person.id}`,
  label: `${person.name}'s jobs`,
  settings: { personId: person.id },
}));

function parsePerson(raw: unknown): { personId: number } {
  return {
    personId:
      typeof raw === 'object' &&
      raw !== null &&
      'personId' in raw &&
      typeof raw.personId === 'number'
        ? raw.personId
        : -1,
  };
}

export const personJobsWidget = defineWidget({
  id: PERSON_JOBS,
  name: "A person's jobs",
  sizes: ['1x3', '1x2', '2x2', '2x3'],
  parse: parsePerson,
  useChoices: () => jobChoices,
  Component: PersonJobsTile,
});
