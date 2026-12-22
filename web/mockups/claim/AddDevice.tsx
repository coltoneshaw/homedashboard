import { Group, Stack } from '@mantine/core';
import { IconAlertTriangle, IconCircleCheck, IconDeviceTablet } from '@tabler/icons-react';
import { useState } from 'react';
import { Route, Routes } from 'react-router';
import { AdminPage } from '@/modules/admin/AdminPage';
import { Badge, Button, Callout, Dialog, Form, Icon, Panel, Text } from '@/shared/ds';
import type { FormField } from '@/shared/ds';

interface CodeDraft {
  code: string;
}

interface NameDraft {
  name: string;
  kind: string;
}

const codeFields: readonly FormField<CodeDraft>[] = [
  { kind: 'text', key: 'code', label: 'Code on the screen', isRequired: true },
];

const nameFields: readonly FormField<NameDraft>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true },
  {
    kind: 'select',
    key: 'kind',
    label: 'Kind',
    options: [
      { value: 'wall', label: 'Wall' },
      { value: 'browser', label: 'Browser' },
    ],
  },
];

function CodeStep({ error }: { error?: string }) {
  const [draft, setDraft] = useState<CodeDraft>({ code: error ? 'K7QM-3XPB' : 'K7QM-3XPD' });
  return (
    <Form
      fields={codeFields}
      value={draft}
      onChange={setDraft}
      onSubmit={() => undefined}
      onCancel={() => undefined}
      submitLabel="Next"
      error={error}
    />
  );
}

/**
Which browser asked, when, and from where: what a parent checks before the
screen is theirs.
*/
function Asker({ isSameNetwork }: { isSameNetwork: boolean }) {
  return (
    <Panel kind="outlined" p="md">
      <Group gap="md" wrap="nowrap" align="flex-start">
        <Icon of={IconDeviceTablet} size="lg" tone="quiet" />
        <Stack gap={4} style={{ flex: 1 }}>
          <Text kind="strong">Chrome on Android</Text>
          <Text size="sm" tone="quiet">
            Asked 1 min ago
          </Text>
        </Stack>
        {isSameNetwork ? (
          <Badge tone="good">Your network</Badge>
        ) : (
          <Badge tone="urgent">Other network</Badge>
        )}
      </Group>
    </Panel>
  );
}

function CheckStep({ isSameNetwork, error }: { isSameNetwork: boolean; error?: string }) {
  const [draft, setDraft] = useState<NameDraft>({ name: 'Kitchen tablet', kind: 'wall' });
  return (
    <Stack gap="md">
      <Asker isSameNetwork={isSameNetwork} />
      {isSameNetwork ? null : (
        <Callout kind="attention" title="Not on your network" icon={<Icon of={IconAlertTriangle} />}>
          Add it only if you can see the screen.
        </Callout>
      )}
      <Form
        fields={nameFields}
        value={draft}
        onChange={setDraft}
        onSubmit={() => undefined}
        onCancel={() => undefined}
        submitLabel={isSameNetwork ? 'Add' : 'Add anyway'}
        error={error}
      />
    </Stack>
  );
}

function Done() {
  return (
    <Stack align="center" gap="md" py="md">
      <Icon of={IconCircleCheck} size="xl" tone="active" />
      <Text size="lg" kind="strong">
        Kitchen tablet added
      </Text>
      <Button>Close</Button>
    </Stack>
  );
}

function Step({ state }: { state: string }) {
  switch (state) {
    case 'wrong-code':
      return <CodeStep error="That code does not work. Check the screen." />;
    case 'too-many':
      return <CodeStep error="Too many tries. Try again in 15 min." />;
    case 'check':
      return <CheckStep isSameNetwork />;
    case 'other-network':
      return <CheckStep isSameNetwork={false} />;
    case 'name-taken':
      return <CheckStep isSameNetwork error="Another screen has that name." />;
    case 'done':
      return <Done />;
    default:
      return <CodeStep />;
  }
}

/**
Screen C: Admin, Devices, Add a device. The real Admin page behind, and the
dialog this design adds, at each of its steps.
*/
export function AddDevice({ state }: { state: string }) {
  return (
    <>
      <Routes>
        <Route path="/admin/*" element={<AdminPage />} />
      </Routes>
      <Dialog opened onClose={() => undefined} title={state === 'done' ? undefined : 'Add a device'} centered size="md">
        <div data-ready className="roomy">
          <Step state={state} />
        </div>
      </Dialog>
    </>
  );
}
