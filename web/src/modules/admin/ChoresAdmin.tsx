import { cadences } from './adminFixtures';
import type { ChoreRow } from './adminFixtures';
import { personChoices, rowActions, useAdmin } from './adminStore';
import { CrudAdmin, PersonCell } from './CrudAdmin';

/**
Admin, Chores: the job list, who does each one, how often, and its stars.
*/
export function ChoresAdmin() {
  const [chores, setChores] = useAdmin('chores');
  const [people] = useAdmin('people');
  const blank: ChoreRow = {
    id: '',
    title: '',
    personId: people[0]?.id ?? '',
    cadence: 'Weekly',
    stars: 1,
  };
  return (
    <CrudAdmin
      title="Chores"
      about="Each job belongs to one person and comes back every week or every month."
      addLabel="Add a job"
      rows={chores}
      blank={blank}
      nameOf={(chore) => chore.title}
      columns={[
        { header: 'Job', cell: (chore) => chore.title },
        {
          header: 'Who',
          cell: (chore) => (
            <PersonCell
              person={people.find((person) => person.id === chore.personId)}
              nobody="Nobody"
            />
          ),
        },
        { header: 'How often', cell: (chore) => chore.cadence },
        { header: 'Stars', cell: (chore) => chore.stars },
      ]}
      fields={[
        { kind: 'text', key: 'title', label: 'Job', isRequired: true },
        { kind: 'select', key: 'personId', label: 'Who', options: personChoices(people) },
        { kind: 'select', key: 'cadence', label: 'How often', options: cadences },
        { kind: 'number', key: 'stars', label: 'Stars', min: 1, max: 5 },
      ]}
      {...rowActions(chores, setChores)}
    />
  );
}
