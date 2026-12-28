import { defineWidget, useFamily } from '@/shared/board';
import { noChores } from './noChores';
import { PersonJobsPreview, PersonJobsTile } from './PersonJobsTile';

const PERSON_JOBS = 'chores.person';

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

function usePersonChoices() {
  const { people } = useFamily();
  return people.map((person) => ({
    id: `${PERSON_JOBS}:${person.id}`,
    label: `${person.name}'s jobs`,
    settings: { personId: person.id },
  }));
}

export const personJobsWidget = defineWidget({
  id: PERSON_JOBS,
  name: "A person's jobs",
  sizes: ['1x1', '2x1', '2x2'],
  parse: parsePerson,
  useChoices: usePersonChoices,
  Component: PersonJobsTile,
  Preview: PersonJobsPreview,
  emptyState: noChores,
});
