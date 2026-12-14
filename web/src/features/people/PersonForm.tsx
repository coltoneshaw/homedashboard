import {
  Alert,
  Button,
  ColorInput,
  Group,
  NativeSelect,
  NumberInput,
  Stack,
  Switch,
  TextInput,
} from '@mantine/core';
import { useForm } from '@mantine/form';
import { useState } from 'react';
import type { PersonDetail, PersonInput } from '@/lib/wire';
import { useSession } from '@/shared/session/useSession';
import { isTheirsAlone, onlyTheyCan } from './pinRules';
import { useCreatePerson, useUpdatePerson } from './usePersonMutations';

/**
Colours in the Blocks palette that a person can be. Yellow and coral are not
offered: on the wall yellow means the whole family and coral means "needs
attention".
*/
const PERSON_COLORS = [
  '#9ec9ff',
  '#ffb3d4',
  '#9be7b8',
  '#cbb8ff',
  '#ffc9a3',
  '#a3e4e0',
  '#d9c2a7',
  '#c9d88a',
];

interface PersonFormValues {
  name: string;
  initial: string;
  color: string;
  role: PersonInput['role'];
  birthday: string;
  ssoSubject: string;
  // A number input is empty while someone retypes it, so it holds '' as well.
  sortOrder: number | string;
  active: boolean;
}

function toInput(values: PersonFormValues): PersonInput {
  const birthday = values.birthday.trim();
  const ssoSubject = values.ssoSubject.trim();
  return {
    name: values.name.trim(),
    initial: values.initial.trim(),
    color: values.color.toLowerCase(),
    role: values.role,
    sortOrder: Number(values.sortOrder),
    active: values.active,
    // Left out when empty: the server stores what is sent, so that clears them.
    ...(birthday !== '' && { birthday }),
    ...(ssoSubject !== '' && { ssoSubject }),
  };
}

interface PersonFormProperties {
  /**
  The person to change; left out to add someone.
  */
  person?: PersonDetail | undefined;
  /**
  Where a new person goes in the order: after everyone there is.
  */
  nextSortOrder: number;
  onDone: () => void;
}

/**
The form for adding or changing a person: what the wall shows of them (name,
initial, colour, order), whether they are a parent, and how they sign in.
*/
export function PersonForm({ person, nextSortOrder, onDone }: PersonFormProperties) {
  const session = useSession();
  const create = useCreatePerson();
  const update = useUpdatePerson();
  const isLocked = person !== undefined && isTheirsAlone(person, session);
  const lockedNote = person !== undefined && isLocked ? onlyTheyCan(person) : undefined;
  // Until someone types an initial of their own, a new person's follows the name.
  const [followsName, setFollowsName] = useState(person === undefined);

  const form = useForm<PersonFormValues>({
    initialValues: {
      name: person?.name ?? '',
      initial: person?.initial ?? '',
      color: person?.color ?? PERSON_COLORS[0] ?? '',
      role: person?.role ?? 'kid',
      birthday: person?.birthday ?? '',
      ssoSubject: person?.ssoSubject ?? '',
      sortOrder: person?.sortOrder ?? nextSortOrder,
      active: person?.active ?? true,
    },
    validate: {
      name: (value) => {
        const name = value.trim();
        if (name === '') return 'Give them a name';
        return name.length > 40 ? 'At most 40 characters' : null;
      },
      initial: (value) => {
        const initial = value.trim();
        return initial.length === 0 || initial.length > 2 ? 'One or two letters' : null;
      },
      color: (value) =>
        /^#[0-9a-f]{6}$/i.test(value) ? null : 'A colour as six hex digits, such as #9ec9ff',
      ssoSubject: (value) => (value.trim().length > 120 ? 'At most 120 characters' : null),
      sortOrder: (value) =>
        typeof value === 'number' && value >= 0 && value <= 999 ? null : 'A number from 0 to 999',
    },
  });

  const saving = person === undefined ? create : update;
  const submit = form.onSubmit((values) => {
    const input = toInput(values);
    if (person === undefined) create.mutate(input, { onSuccess: onDone });
    else update.mutate({ id: person.id, input }, { onSuccess: onDone });
  });

  return (
    <form onSubmit={submit} noValidate>
      <Stack gap="sm">
        {saving.isError && (
          <Alert color="red" title="Could not save" role="alert">
            {saving.error.message}
          </Alert>
        )}
        <Group grow align="flex-start">
          <TextInput
            label="Name"
            description="As the wall writes it"
            required
            maxLength={40}
            {...form.getInputProps('name')}
            onChange={(event) => {
              const name = event.currentTarget.value;
              form.setFieldValue('name', name);
              if (followsName) form.setFieldValue('initial', name.trim().slice(0, 1).toUpperCase());
            }}
          />
          <TextInput
            label="Initial"
            description="On their face"
            required
            maxLength={2}
            {...form.getInputProps('initial')}
            onChange={(event) => {
              setFollowsName(false);
              form.setFieldValue('initial', event.currentTarget.value);
            }}
          />
        </Group>
        <ColorInput
          label="Colour"
          description="Theirs everywhere on the wall"
          format="hex"
          swatches={PERSON_COLORS}
          swatchesPerRow={8}
          disallowInput={false}
          {...form.getInputProps('color')}
        />
        <Group grow align="flex-start">
          <NativeSelect
            label="Role"
            description={lockedNote ?? 'A parent can open Admin'}
            data={[
              { value: 'parent', label: 'Parent' },
              { value: 'kid', label: 'Kid' },
            ]}
            disabled={isLocked}
            {...form.getInputProps('role')}
          />
          <NumberInput
            label="Order"
            description="Lower comes first"
            min={0}
            max={999}
            allowDecimal={false}
            allowNegative={false}
            {...form.getInputProps('sortOrder')}
          />
        </Group>
        <TextInput
          label="Birthday"
          description="Optional. The birthday theme uses it"
          type="date"
          {...form.getInputProps('birthday')}
        />
        <TextInput
          label="Sign-in name"
          description={
            lockedNote ?? 'Optional. The username the sign-in proxy (Authentik) reports for them'
          }
          maxLength={120}
          autoCapitalize="none"
          autoCorrect="off"
          spellCheck={false}
          disabled={isLocked}
          {...form.getInputProps('ssoSubject')}
        />
        <Switch
          label="Shows on the wall"
          description="Turn off instead of deleting someone who still has things to their name"
          {...form.getInputProps('active', { type: 'checkbox' })}
        />
        <Group justify="flex-end">
          <Button variant="default" onClick={onDone}>
            Cancel
          </Button>
          <Button type="submit" loading={saving.isPending}>
            {person === undefined ? 'Add person' : 'Save'}
          </Button>
        </Group>
      </Stack>
    </form>
  );
}
