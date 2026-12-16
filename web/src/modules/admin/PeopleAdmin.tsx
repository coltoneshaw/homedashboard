import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import type { PersonDetailList, PersonInput } from '@/lib/wire';
import { CrudAdmin, PersonCell, useServerRows } from '@/shared/admin';
import { useSession } from '@/shared/board';
import { Badge, Button, Callout, personColours, samplePeople } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { roles } from './adminFixtures';

/**
A person as the form edits them. The PIN is only ever typed: the server
says whether there is one and never what it is.
*/
interface Profile {
  id: string;
  name: string;
  color: string;
  role: (typeof roles)[number];
  birthday: string;
  pin: string;
  hasPin: boolean;
  place: number;
  /**
  A kid arranges their own page unless a parent switches this off.
  */
  canArrange: boolean;
}

const blank: Profile = {
  id: '',
  name: '',
  color: samplePeople[0].color,
  role: 'Kid',
  birthday: '',
  pin: '',
  hasPin: false,
  place: 0,
  canArrange: true,
};

function profilesOf(list: PersonDetailList): readonly Profile[] {
  return list.people.map((person) => ({
    id: String(person.id),
    name: person.name,
    color: person.color,
    role: person.role === 'parent' ? 'Adult' : 'Kid',
    birthday: person.birthday ?? '',
    pin: '',
    hasPin: person.hasPin,
    place: person.sortOrder,
    canArrange: !person.boardLocked,
  }));
}

function inputOf(profile: Profile): PersonInput {
  const name = profile.name.trim();
  return {
    name,
    initial: name.slice(0, 1).toUpperCase(),
    color: profile.color.toLowerCase(),
    role: profile.role === 'Adult' ? 'parent' : 'kid',
    ...(profile.birthday !== '' && { birthday: profile.birthday }),
    sortOrder: profile.place,
    active: true,
    // An adult always arranges, so the lock is only ever a kid's.
    boardLocked: profile.role === 'Kid' && !profile.canArrange,
  };
}

// The colours a person can still be: the list, less what the others have.
function freeColours(people: readonly Profile[], id?: string): string[] {
  const taken = new Set(people.filter((person) => person.id !== id).map((person) => person.color));
  return personColours.map((colour) => colour.value).filter((colour) => !taken.has(colour));
}

/**
Admin, People: the family as the server keeps it. Profiles, colours, roles
and PINs; what is changed here is what every screen shows.
*/
export function PeopleAdmin() {
  const me = useSession().data?.personId;
  // The server's rule, so a button it would refuse is not offered: once a
  // parent has a PIN, only they can change it.
  const canRemovePin = (person: Profile) =>
    person.hasPin && (person.role === 'Kid' || person.id === String(me));
  const people = useServerRows({
    keys: qk.people,
    list: () => api('GET /people/details'),
    rowsOf: profilesOf,
    create: (profile) => api('POST /people', { body: inputOf(profile) }),
    update: (profile) =>
      api('PUT /people/{id}', { path: { id: Number(profile.id) }, body: inputOf(profile) }),
    remove: (id) => api('DELETE /people/{id}', { path: { id: Number(id) } }),
    // A PIN has an endpoint of its own; it is sent only when one was typed.
    after: async (profile, id) => {
      if (profile.pin !== '') {
        await api('PUT /people/{id}/pin', { path: { id: Number(id) }, body: { pin: profile.pin } });
      }
    },
  });
  return (
    <QueryState query={people.rows} errorTitle="Could not load the family">
      {(rows) => (
        <CrudAdmin
          title="People"
          about="Everyone with a face on the wall. A PIN says who is there and a colour says whose something is, so no two people share either."
          addLabel="Add a person"
          rows={rows}
          blank={{ ...blank, place: rows.length, color: freeColours(rows)[0] ?? blank.color }}
          nameOf={(person) => person.name}
          columns={[
            { header: 'Name', cell: (person) => <PersonCell person={person} nobody="" /> },
            { header: 'Role', cell: (person) => person.role },
            { header: 'Birthday', cell: (person) => person.birthday },
            {
              header: 'PIN',
              cell: (person) =>
                person.hasPin ? (
                  <Badge tone="good">PIN set</Badge>
                ) : (
                  <Badge tone="plain">No PIN</Badge>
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
              // A colour is one person's: only the ones nobody else has are offered.
              swatches: (draft) => freeColours(rows, draft.id),
              pattern: /^#[\da-f]{6}$/i,
              patternError: 'Pick a colour',
            },
            { kind: 'select', key: 'role', label: 'Adult or kid', options: roles },
            {
              kind: 'text',
              key: 'birthday',
              label: 'Birthday',
              description: 'As year-month-day, like 2015-05-02',
              pattern: /^\d{4}-\d{2}-\d{2}$/,
              patternError: 'Write it as year-month-day, like 2015-05-02',
            },
            {
              kind: 'switch',
              key: 'canArrange',
              label: 'Can arrange their own page',
              description:
                'Signed in as themselves, they can move, add and remove the tiles on their page. Off, only a parent can.',
              isShown: (draft) => draft.role === 'Kid',
            },
            {
              kind: 'secret',
              key: 'pin',
              label: 'New PIN',
              description:
                'Four to eight digits. Leave it empty to keep things as they are. Only a parent can change their own.',
              pattern: /^\d{4,8}$/,
              patternError: 'A PIN is four to eight digits',
            },
          ]}
          rowActions={(person) =>
            canRemovePin(person) ? (
              <Button
                size="compact-sm"
                kind="quiet"
                aria-label={`Remove the PIN of ${person.name}`}
                disabled={people.isSaving}
                onClick={() => {
                  people.run(() =>
                    api('DELETE /people/{id}/pin', { path: { id: Number(person.id) } }),
                  );
                }}
              >
                Remove PIN
              </Button>
            ) : null
          }
          onAdd={people.onAdd}
          onSave={people.onSave}
          onRemove={people.onRemove}
        >
          {people.error ? (
            <Callout kind="error" title="That did not save">
              {people.error.message}
            </Callout>
          ) : null}
        </CrudAdmin>
      )}
    </QueryState>
  );
}
