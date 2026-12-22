import { Box } from '@mantine/core';
import { IconCircleCheck } from '@tabler/icons-react';
import { useState } from 'react';
import { Button, Form, Icon, Panel, Text, TextLink, Title } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { Frame } from './Frame';

interface CodeDraft {
  setupCode: string;
}

interface NewParentDraft {
  name: string;
  pin: string;
  deviceName: string;
  kind: string;
}

interface ExistingParentDraft {
  pin: string;
  deviceName: string;
  kind: string;
}

const kinds = [
  { value: 'wall', label: 'Wall' },
  { value: 'browser', label: 'Browser' },
];

const codeFields: readonly FormField<CodeDraft>[] = [
  { kind: 'text', key: 'setupCode', label: 'Setup code', isRequired: true },
];

const pin = /^\d{4,8}$/;

const newParentFields: readonly FormField<NewParentDraft>[] = [
  { kind: 'text', key: 'name', label: 'Your name', isRequired: true },
  {
    kind: 'secret',
    key: 'pin',
    label: 'Your PIN',
    description: '4 to 8 digits',
    isRequired: true,
    pattern: pin,
    patternError: '4 to 8 digits',
  },
  { kind: 'text', key: 'deviceName', label: 'Screen name', isRequired: true },
  { kind: 'select', key: 'kind', label: 'Kind', options: kinds },
];

const existingParentFields: readonly FormField<ExistingParentDraft>[] = [
  {
    kind: 'secret',
    key: 'pin',
    label: 'Parent PIN',
    isRequired: true,
    pattern: pin,
    patternError: '4 to 8 digits',
  },
  { kind: 'text', key: 'deviceName', label: 'Screen name', isRequired: true },
  { kind: 'select', key: 'kind', label: 'Kind', options: kinds },
];

function Back() {
  return (
    <TextLink href="#back" size="lg">
      Back
    </TextLink>
  );
}

function Card({ title, children }: { title: string; children: React.ReactNode }) {
  return (
    <Box w="100%" maw="36rem" className="roomy">
      <Panel kind="surface" p="xl">
        <Title order={2} mb="lg">
          {title}
        </Title>
        {children}
      </Panel>
    </Box>
  );
}

function CodeStep({ typed, error }: { typed: string; error?: string }) {
  const [draft, setDraft] = useState<CodeDraft>({ setupCode: typed });
  return (
    <Frame foot={<Back />}>
      <Card title="Set up">
        <Form
          fields={codeFields}
          value={draft}
          onChange={setDraft}
          onSubmit={() => undefined}
          submitLabel="Next"
          error={error}
        >
          <Text tone="quiet">It is in the server log.</Text>
        </Form>
      </Card>
    </Frame>
  );
}

function NewParentStep({ error }: { error?: string }) {
  const [draft, setDraft] = useState<NewParentDraft>({
    name: 'Colton',
    pin: '4821',
    deviceName: 'Kitchen wall',
    kind: 'wall',
  });
  return (
    <Frame foot={<Back />}>
      <Card title="Set up">
        <Form
          fields={newParentFields}
          value={draft}
          onChange={setDraft}
          onSubmit={() => undefined}
          submitLabel="Set up"
          error={error}
        />
      </Card>
    </Frame>
  );
}

function ExistingParentStep({ error }: { error?: string }) {
  const [draft, setDraft] = useState<ExistingParentDraft>({
    pin: error ? '1111' : '4821',
    deviceName: 'Kitchen wall',
    kind: 'wall',
  });
  return (
    <Frame foot={<Back />}>
      <Card title="Set up">
        <Form
          fields={existingParentFields}
          value={draft}
          onChange={setDraft}
          onSubmit={() => undefined}
          submitLabel="Set up"
          error={error}
        />
      </Card>
    </Frame>
  );
}

function Done() {
  return (
    <Frame>
      <Icon of={IconCircleCheck} size="hero" tone="active" />
      <Title order={1} ta="center">Kitchen wall is set up</Title>
      <Box style={{ display: 'flex', gap: 'var(--mantine-spacing-md)', flexWrap: 'wrap', justifyContent: 'center' }}>
        <Button size="xl">Add a device</Button>
        <Button size="xl" kind="quiet">
          Open the wall
        </Button>
      </Box>
    </Frame>
  );
}

/**
Screen B: First time? The setup code, then who the first parent is.
*/
export function FirstTime({ state }: { state: string }) {
  switch (state) {
    case 'wrong-code':
      return <CodeStep typed="K7QM-3XPD-HR4X" error="That code does not work." />;
    case 'too-many':
      return <CodeStep typed="K7QM-3XPD-HR4X" error="Too many tries. Try again in 12 min." />;
    case 'new-parent':
      return <NewParentStep />;
    case 'existing-parent':
      return <ExistingParentStep />;
    case 'wrong-pin':
      return <ExistingParentStep error="Wrong PIN." />;
    case 'done':
      return <Done />;
    default:
      return <CodeStep typed="" />;
  }
}
