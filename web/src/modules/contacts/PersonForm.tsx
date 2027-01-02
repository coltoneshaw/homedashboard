import { useState } from 'react';
import { Dialog, Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { PeopleContact, PeopleDateInput } from '@/lib/wire';
import { MONTH_NAMES } from './peopleWords';
import { useAddPerson, useChangePerson, useSaveDates } from './usePeople';

type DateRow = Record<'kind' | 'label' | 'month' | 'day' | 'year', string>;

interface Draft {
  name: string;
  who: string;
  dates: readonly DateRow[];
  isParentsOnly: boolean;
}

const blank: DateRow = { kind: 'birthday', label: '', month: '1', day: '1', year: '' };

const fields: readonly FormField<Draft>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true },
  { kind: 'text', key: 'who', label: 'Who they are', placeholder: 'Grandma, Neighbor, Teacher' },
  {
    kind: 'group',
    key: 'dates',
    label: 'Dates',
    rowName: 'date',
    addLabel: 'Add date',
    max: 5,
    maxNote: 'Five dates at most',
    blank,
    fields: [
      {
        kind: 'select',
        key: 'kind',
        label: 'Kind',
        options: [
          { value: 'birthday', label: 'Birthday' },
          { value: 'anniversary', label: 'Anniversary' },
          { value: 'other', label: 'Other' },
        ],
      },
      { kind: 'text', key: 'label', label: 'Name it', isShown: (row) => row.kind === 'other' },
      {
        kind: 'select',
        key: 'month',
        label: 'Month',
        options: MONTH_NAMES.map((name, index) => ({ value: String(index + 1), label: name })),
      },
      {
        kind: 'select',
        key: 'day',
        label: 'Day',
        options: Array.from({ length: 31 }, (_, index) => ({
          value: String(index + 1),
          label: String(index + 1),
        })),
      },
      { kind: 'amount', key: 'year', label: 'Year' },
    ],
  },
  { kind: 'switch', key: 'isParentsOnly', label: 'Only parents see' },
];

const emptyDraft: Draft = { name: '', who: '', dates: [], isParentsOnly: false };

const draftOf = (person: PeopleContact | undefined): Draft =>
  person === undefined
    ? emptyDraft
    : {
        name: person.name,
        who: person.who ?? '',
        isParentsOnly: person.isParentsOnly,
        dates: person.dates.map((date) => ({
          kind: date.kind,
          label: date.label ?? '',
          month: String(date.month),
          day: String(date.day),
          year: date.year === undefined ? '' : String(date.year),
        })),
      };

const kinds = new Set<string>(['birthday', 'anniversary', 'other']);

/**
The dates a form holds as the server takes them. A year left empty is left out.
*/
export function datesOf(rows: readonly DateRow[]): PeopleDateInput[] {
  return rows.map((row) => {
    const kind = kinds.has(row.kind) ? (row.kind as PeopleDateInput['kind']) : 'birthday';
    const label = row.label.trim();
    return {
      kind,
      ...(kind === 'other' && label !== '' ? { label } : {}),
      month: Number(row.month),
      day: Number(row.day),
      ...(row.year.trim() === '' ? {} : { year: Number(row.year) }),
    };
  });
}

interface PersonFormProperties {
  /**
  Who is being changed; left out to add someone.
  */
  person?: PeopleContact;
  opened: boolean;
  onClose: () => void;
}

/**
Add person, and the same form to edit one. Only a parent gets to it.
*/
export function PersonForm({ person, opened, onClose }: PersonFormProperties) {
  const add = useAddPerson();
  const change = useChangePerson();
  const saveDates = useSaveDates();
  const [draft, setDraft] = useState<Draft>(() => draftOf(person));
  return (
    <Dialog
      opened={opened}
      onClose={onClose}
      title={person === undefined ? 'Add person' : 'Edit person'}
      centered
      size="xl"
    >
      <Form
        fields={fields}
        value={draft}
        onChange={setDraft}
        submitLabel="Save"
        onCancel={onClose}
        onSubmit={() => {
          const who = draft.who.trim();
          const dates = datesOf(draft.dates);
          if (person === undefined) {
            add.mutate(
              {
                name: draft.name.trim(),
                ...(who === '' ? {} : { who }),
                isParentsOnly: draft.isParentsOnly,
                dates,
              },
              { onSuccess: onClose },
            );
            return;
          }
          change.mutate(
            {
              id: person.id,
              body: {
                name: draft.name.trim(),
                ...(who === '' ? { clearWho: true } : { who }),
                isParentsOnly: draft.isParentsOnly,
              },
            },
            {
              onSuccess: () => {
                saveDates.mutate({ id: person.id, dates }, { onSuccess: onClose });
              },
            },
          );
        }}
      />
    </Dialog>
  );
}
