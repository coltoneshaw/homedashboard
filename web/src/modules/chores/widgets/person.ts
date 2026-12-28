import { defineWidget, parsePersonSettings, useFamily } from '@/shared/board';
import { noChores } from './noChores';
import { PersonJobsPreview, PersonJobsTile } from './PersonJobsTile';

const PERSON_JOBS = 'chores.person';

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
  sizes: ['1x1', '1x2', '2x1', '2x2'],
  parse: parsePersonSettings,
  useChoices: usePersonChoices,
  Component: PersonJobsTile,
  Preview: PersonJobsPreview,
  emptyState: noChores,
});
