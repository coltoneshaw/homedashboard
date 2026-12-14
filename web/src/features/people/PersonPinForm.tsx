import { Alert, Button, Code, Group, PasswordInput, Stack, Text } from '@mantine/core';
import { useForm } from '@mantine/form';
import type { PersonDetail } from '@/lib/wire';
import { useSession } from '@/shared/session/useSession';
import { ConfirmDelete } from '@/shared/ui/ConfirmDelete';
import { isTheirsAlone, onlyTheyCan } from './pinRules';
import { useChangePersonPin } from './usePersonMutations';

interface PersonPinFormProperties {
  person: PersonDetail;
  onDone: () => void;
}

/**
Sets, changes or removes one person's PIN. Another parent's PIN is theirs
alone: the form says so instead of offering anything, and says how a forgotten
one is reset.
*/
export function PersonPinForm({ person, onDone }: PersonPinFormProperties) {
  const session = useSession();
  const change = useChangePersonPin();
  const isMine = session.personId === person.id;
  const form = useForm({
    initialValues: { pin: '' },
    validate: { pin: (value) => (/^\d{4,8}$/.test(value) ? null : 'A PIN is 4 to 8 digits') },
  });

  if (isTheirsAlone(person, session)) {
    return (
      <Stack gap="sm">
        <Alert color="gray" title={onlyTheyCan(person)}>
          A parent's PIN is theirs alone, so nobody else can sign in as them.
        </Alert>
        <Text size="sm" c="dimmed">
          If it is forgotten, reset it on the server:{' '}
          <Code>homedashboard pin reset {person.name}</Code>
        </Text>
        <Group justify="flex-end">
          <Button variant="default" onClick={onDone}>
            Close
          </Button>
        </Group>
      </Stack>
    );
  }

  return (
    <form
      onSubmit={form.onSubmit(({ pin }) => {
        change.mutate({ id: person.id, pin }, { onSuccess: onDone });
      })}
      noValidate
    >
      <Stack gap="sm">
        {change.isError && (
          <Alert color="red" title="Could not change the PIN" role="alert">
            {change.error.message}
          </Alert>
        )}
        <PasswordInput
          label={person.hasPin ? 'New PIN' : 'PIN'}
          description="4 to 8 digits"
          inputMode="numeric"
          autoComplete="off"
          maxLength={8}
          {...form.getInputProps('pin')}
        />
        <Text size="sm" c="dimmed">
          {isMine
            ? 'Changing your own PIN locks Admin on every screen. Enter the new one to carry on.'
            : `${person.name} is signed out wherever they are signed in.`}
        </Text>
        <Group justify="space-between">
          {person.hasPin ? (
            <ConfirmDelete
              label="Remove PIN"
              title={`Remove ${person.name}'s PIN?`}
              message={
                person.role === 'parent'
                  ? `Without a PIN ${person.name} cannot open Admin from a screen.`
                  : `Without a PIN ${person.name} cannot unlock what is theirs alone.`
              }
              busy={change.isPending}
              onConfirm={() => {
                change.mutate({ id: person.id, pin: null }, { onSuccess: onDone });
              }}
            />
          ) : (
            <span />
          )}
          <Group gap="xs">
            <Button variant="default" onClick={onDone}>
              Cancel
            </Button>
            <Button type="submit" loading={change.isPending}>
              Save PIN
            </Button>
          </Group>
        </Group>
      </Stack>
    </form>
  );
}
