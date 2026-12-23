import { Stack } from '@mantine/core';
import { useState } from 'react';
import type { IdleSettings, Settings } from '@/lib/wire';
import { Callout, Form, Text, Title } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { useHousehold, useSaveIdleSeconds } from './useHousehold';
import { useIdleSettings, useSaveDimPercent } from './useIdleSettings';

interface Draft {
  idleSeconds: number;
  dimPercent: number;
}

/**
The bounds the server and the schema hold each to.
*/
const fields: readonly FormField<Draft>[] = [
  {
    kind: 'number',
    key: 'idleSeconds',
    label: 'Seconds before a screen forgets who is here',
    min: 15,
    max: 3600,
  },
  {
    kind: 'number',
    key: 'dimPercent',
    label: 'Dim photos to (percent)',
    min: 10,
    max: 100,
  },
];

function IdleForm({ held, idle }: { held: Settings; idle: IdleSettings }) {
  const save = useSaveIdleSeconds();
  const dim = useSaveDimPercent();
  const [draft, setDraft] = useState<Draft>({
    idleSeconds: held.idleSeconds,
    dimPercent: idle.dimPercent,
  });
  const writes = [save, dim];
  const isSent = writes.some((write) => write.isSuccess || write.isError);
  return (
    <Form
      fields={fields}
      value={draft}
      onChange={setDraft}
      error={save.error?.message ?? dim.error?.message}
      isBusy={writes.some((write) => write.isPending)}
      onSubmit={(done) => {
        if (done.idleSeconds !== held.idleSeconds) {
          save.mutate({ held, idleSeconds: done.idleSeconds });
        }
        if (done.dimPercent !== idle.dimPercent) {
          dim.mutate({ held: idle, dimPercent: done.dimPercent });
        }
      }}
    >
      {isSent && writes.every((write) => !write.isError && !write.isPending) ? (
        <Callout kind="success" title="Saved">
          Every screen in the house follows it now.
        </Callout>
      ) : null}
    </Form>
  );
}

/**
Admin, Screens: how the screens in the house behave. How long one waits
with nobody touching it before it forgets who is here (a screen enrolled
with its own idle time keeps that instead), and how bright the photos are
when nobody is using it.
*/
export function ScreensAdmin() {
  const household = useHousehold();
  const idle = useIdleSettings();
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
        {(held) => (
          <QueryState query={idle} errorTitle="Could not load the idle photo settings">
            {(idleHeld) => <IdleForm held={held} idle={idleHeld} />}
          </QueryState>
        )}
      </QueryState>
    </Stack>
  );
}
