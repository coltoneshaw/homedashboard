import { Stack } from '@mantine/core';
import { useState } from 'react';
import type { Settings } from '@/lib/wire';
import { Callout, Form, Text, Title } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useHousehold, useSaveIdleSeconds } from './useHousehold';

interface Draft {
  idleSeconds: number;
}

/**
The bounds the server and the schema hold the idle seconds to.
*/
const fields: readonly FormField<Draft>[] = [
  {
    kind: 'number',
    key: 'idleSeconds',
    label: 'Seconds before a screen forgets who is here',
    min: 15,
    max: 3600,
  },
];

function IdleForm({ held }: { held: Settings }) {
  const save = useSaveIdleSeconds();
  const [draft, setDraft] = useState<Draft>({ idleSeconds: held.idleSeconds });
  return (
    <Form
      fields={fields}
      value={draft}
      onChange={setDraft}
      error={save.error?.message}
      isBusy={save.isPending}
      onSubmit={(done) => {
        save.mutate({ held, idleSeconds: done.idleSeconds });
      }}
    >
      {save.isSuccess ? (
        <Callout kind="success" title="Saved">
          Every screen in the house follows it now.
        </Callout>
      ) : null}
    </Form>
  );
}

/**
Admin, Screens: how the screens in the house behave. For now, how long one
waits with nobody touching it before it forgets who is here. A screen
enrolled with its own idle time keeps that instead.
*/
export function ScreensAdmin() {
  const household = useHousehold();
  return (
    <Stack gap="md">
      <Stack gap={0}>
        <Title order={2}>Screens</Title>
        <Text tone="quiet">
          When nobody touches a screen for this long, whoever tapped their face is signed out and a
          parent stops acting for a child. A page read without touching keeps them for as long as a
          PIN lasts.
        </Text>
      </Stack>
      <QueryState query={household} errorTitle="Could not load the settings">
        {(held) => <IdleForm held={held} />}
      </QueryState>
    </Stack>
  );
}
