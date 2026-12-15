import { Badge } from '@mantine/core';
import { samplePeople } from '@/shared/ds';
import { roles } from './adminFixtures';
import type { PersonRow } from './adminFixtures';
import { rowActions, useAdmin } from './adminStore';
import { CrudAdmin, PersonCell } from './CrudAdmin';

const blank: PersonRow = {
  id: '',
  name: '',
  color: samplePeople[0].color,
  role: 'Kid',
  birthday: '',
  pin: '',
};

/**
Admin, People: profiles, colours, roles and PINs.
*/
export function PeopleAdmin() {
  const [people, setPeople] = useAdmin('people');
  return (
    <CrudAdmin
      title="People"
      about="Everyone with a face on the wall. A PIN is what lets an adult into Admin."
      addLabel="Add a person"
      rows={people}
      blank={blank}
      nameOf={(person) => person.name}
      columns={[
        { header: 'Name', cell: (person) => <PersonCell person={person} nobody="" /> },
        { header: 'Role', cell: (person) => person.role },
        { header: 'Birthday', cell: (person) => person.birthday },
        {
          header: 'PIN',
          cell: (person) =>
            person.pin === '' ? (
              <Badge variant="default">No PIN</Badge>
            ) : (
              <Badge color="green">PIN set</Badge>
            ),
        },
      ]}
      fields={[
        { kind: 'text', key: 'name', label: 'Name', isRequired: true },
        {
          kind: 'color',
          key: 'color',
          label: 'Colour',
          isRequired: true,
          swatches: samplePeople.map((person) => person.color),
          pattern: /^#[\da-f]{6}$/i,
          patternError: 'Pick a colour',
        },
        { kind: 'select', key: 'role', label: 'Adult or kid', options: roles },
        { kind: 'text', key: 'birthday', label: 'Birthday', description: 'Like "May 2"' },
        {
          kind: 'secret',
          key: 'pin',
          label: 'PIN',
          description: 'Four digits. Leave it empty for no PIN.',
          pattern: /^\d{4}$/,
          patternError: 'A PIN is four digits',
        },
      ]}
      {...rowActions(people, setPeople)}
    />
  );
}
