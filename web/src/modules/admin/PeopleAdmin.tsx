import { useState } from 'react';
import type { PersonDetailList, PersonInput } from '@/lib/wire';
import { CrudAdmin, PersonCell } from '@/shared/admin';
import { useSession } from '@/shared/board';
import { Badge, Button, Callout, ConfirmDialog, personColours } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { roles } from './adminFixtures';
import { usePeopleAdmin } from './usePeopleAdmin';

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
  /**
  Kept as the server has them and sent back on a save: the form does not
  edit them, and a save that dropped them would change who can sign in.
  */
  ssoSubject: string;
  active: boolean;
  /**
  The letter on their face as the server has it, when it is not the first
  letter of their name: one a parent chose by another way is kept on a
  save. Empty means it follows the name.
  */
  ownInitial: string;
}

const blank: Profile = {
  id: '',
  name: '',
  color: personColours[0].value,
  role: 'Kid',
  birthday: '',
  pin: '',
  hasPin: false,
  place: 0,
  canArrange: true,
  ssoSubject: '',
  active: true,
  ownInitial: '',
};

function initialOf(name: string): string {
  return name.trim().slice(0, 1).toUpperCase();
}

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
    ssoSubject: person.ssoSubject ?? '',
    active: person.active,
    ownInitial: person.initial === initialOf(person.name) ? '' : person.initial,
  }));
}

function inputOf(profile: Profile): PersonInput {
  const name = profile.name.trim();
  return {
    name,
    initial: profile.ownInitial === '' ? initialOf(name) : profile.ownInitial,
    color: profile.color.toLowerCase(),
    role: profile.role === 'Adult' ? 'parent' : 'kid',
    ...(profile.birthday !== '' && { birthday: profile.birthday }),
    ...(profile.ssoSubject !== '' && { ssoSubject: profile.ssoSubject }),
    sortOrder: profile.place,
    active: profile.active,
    // An adult always arranges, so the lock is only ever a kid's.
    boardLocked: profile.role === 'Kid' && !profile.canArrange,
  };
}

/**
What a save changes that signs a person out everywhere: their PIN or their
role. Empty when it changes neither.
*/
function signOutChanges(profile: Profile, before: Profile | undefined): string[] {
  return [
    ...(profile.pin === '' ? [] : ['PIN']),
    ...(before && before.role !== profile.role ? ['role'] : []),
  ];
}

/**
A question asked before a change that signs someone out: who, what, and how
to go on or stop.
*/
interface Asking {
  title: string;
  confirmLabel: string;
  name: string;
  send: () => Promise<unknown>;
  onDone?: () => void;
  onStop?: () => void;
}

// The colors a person can still be: the list, less what the others have.
function freeColors(people: readonly Profile[], id?: string): string[] {
  const taken = new Set(people.filter((person) => person.id !== id).map((person) => person.color));
  return personColours.map((color) => color.value).filter((color) => !taken.has(color));
}

/**
Admin, People: the family as the server keeps it. Profiles, colors, roles
and PINs; what is changed here is what every screen shows.
*/
export function PeopleAdmin() {
  const me = String(useSession().data?.personId ?? '');
  const people = usePeopleAdmin(profilesOf);
  const [asking, setAsking] = useState<Asking>();
  // A parent signed in may change anyone's PIN and role; the server refuses
  // what it does not allow, and the question shows its sentence.
  const askRemovePin = (person: Profile) => {
    setAsking({
      title: `Remove ${person.name}'s PIN?`,
      confirmLabel: 'Remove PIN',
      name: person.name,
      send: () => people.onClearPin(person.id),
    });
  };
  // Changing someone else's PIN or role asks first. The form waits on the
  // answer: yes saves, and stopping keeps the form open as it was.
  const save = (profile: Profile, before: Profile | undefined) => {
    const send = () => people.onSave({ id: profile.id, input: inputOf(profile) }, profile.pin);
    const changes = signOutChanges(profile, before);
    if (profile.id === me || changes.length === 0) return send();
    return new Promise<void>((resolve, reject) => {
      setAsking({
        title: `Change ${profile.name}'s ${changes.join(' and ')}?`,
        confirmLabel: 'Save',
        name: profile.name,
        send,
        onDone: resolve,
        onStop: () => {
          reject(new Error('Nothing was changed.'));
        },
      });
    });
  };
  return (
    <QueryState query={people.rows} errorTitle="Could not load the family">
      {(rows) => (
        <CrudAdmin
          title="People"
          about="Everyone with a face on the wall. A PIN says who is there and a color says whose something is, so no two people share either."
          addLabel="Add a person"
          rows={rows}
          blank={{ ...blank, place: rows.length, color: freeColors(rows)[0] ?? blank.color }}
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
              label: 'Color',
              isRequired: true,
              // A color is one person's: only the ones nobody else has are offered.
              swatches: (draft) => freeColors(rows, draft.id),
              pattern: /^#[\da-f]{6}$/i,
              patternError: 'Pick a color',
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
              description: 'Four to eight digits. Leave it empty to keep things as they are.',
              pattern: /^\d{4,8}$/,
              patternError: 'A PIN is four to eight digits',
            },
          ]}
          rowActions={(person) =>
            person.hasPin ? (
              <Button
                size="compact-sm"
                kind="quiet"
                aria-label={`Remove the PIN of ${person.name}`}
                disabled={people.isSaving}
                onClick={() => {
                  askRemovePin(person);
                }}
              >
                Remove PIN
              </Button>
            ) : null
          }
          onAdd={(profile) =>
            people.onAdd({ id: profile.id, input: inputOf(profile) }, profile.pin)
          }
          onSave={(profile) =>
            save(
              profile,
              rows.find((row) => row.id === profile.id),
            )
          }
          onRemove={people.onRemove}
        >
          {people.pinLeft ? (
            <Callout kind="attention" title="PIN not set">
              {people.pinLeft}
            </Callout>
          ) : null}
          <ConfirmDialog
            opened={asking !== undefined}
            title={asking?.title ?? ''}
            confirmLabel={asking?.confirmLabel ?? ''}
            kind={asking?.confirmLabel === 'Save' ? 'primary' : 'danger'}
            onConfirm={async () => {
              if (!asking) return;
              await asking.send();
              const done = asking.onDone;
              setAsking(undefined);
              done?.();
            }}
            onClose={() => {
              asking?.onStop?.();
              setAsking(undefined);
            }}
          >
            {asking?.name} is signed out everywhere.
          </ConfirmDialog>
        </CrudAdmin>
      )}
    </QueryState>
  );
}
