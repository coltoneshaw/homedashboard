import { Box } from '@mantine/core';
import { IconCircleCheck } from '@tabler/icons-react';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { useNavigate } from 'react-router';
import { ApiError } from '@/lib/api';
import type { Session, SetupCheck } from '@/lib/wire';
import { useAdoptSession } from '@/shared/board';
import { Button, Form, Icon, Panel, Text, TextLink, Title } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { Frame } from './ClaimFrame';
import { useCheckSetup, useFinishSetup } from './useSetup';

const TOO_MANY = 429;
const NOT_FOUND = 404;
const UNAUTHORIZED = 401;

interface CodeDraft {
  setupCode: string;
}

interface ParentDraft {
  name: string;
  pin: string;
  deviceName: string;
  kind: string;
}

const kinds = [
  { value: 'wall', label: 'Wall' },
  { value: 'browser', label: 'Browser' },
];

const digits = /^\d{4,8}$/;

const codeFields: readonly FormField<CodeDraft>[] = [
  { kind: 'text', key: 'setupCode', label: 'Setup code', isRequired: true },
];

const newParentFields: readonly FormField<ParentDraft>[] = [
  { kind: 'text', key: 'name', label: 'Your name', isRequired: true },
  {
    kind: 'secret',
    key: 'pin',
    label: 'Your PIN',
    description: '4 to 8 digits',
    isRequired: true,
    pattern: digits,
    patternError: '4 to 8 digits',
  },
  { kind: 'text', key: 'deviceName', label: 'Screen name', isRequired: true },
  { kind: 'select', key: 'kind', label: 'Kind', options: kinds },
];

const existingParentFields: readonly FormField<ParentDraft>[] = [
  {
    kind: 'secret',
    key: 'pin',
    label: 'Parent PIN',
    isRequired: true,
    pattern: digits,
    patternError: '4 to 8 digits',
  },
  { kind: 'text', key: 'deviceName', label: 'Screen name', isRequired: true },
  { kind: 'select', key: 'kind', label: 'Kind', options: kinds },
];

const DEAD_CODE =
  'That code is used up. Get a new one from the server log: it prints on the hour and when the server starts.';

/**
A refusal of the setup code in plain words. A 429 says how long to wait.
*/
function waitWords(error: ApiError): string {
  const seconds = error.retryAfterSeconds;
  return seconds === undefined
    ? 'Too many tries. Try again in a few minutes.'
    : `Too many tries. Try again in ${String(Math.max(1, Math.ceil(seconds / 60)))} min.`;
}

function Card({ children }: { children: ReactNode }) {
  return (
    <Box w="100%" maw="36rem">
      <Panel kind="surface" p="xl">
        <Title order={2} mb="lg">
          Set up
        </Title>
        {children}
      </Panel>
    </Box>
  );
}

function Back({ onBack }: { onBack: () => void }) {
  return (
    <TextLink
      href="#back"
      size="lg"
      onClick={(event) => {
        event.preventDefault();
        onBack();
      }}
    >
      Back
    </TextLink>
  );
}

function Done({ session, name }: { session: Session; name: string }) {
  const adopt = useAdoptSession();
  const navigate = useNavigate();
  const [isGoing, setIsGoing] = useState(false);
  const go = (to: string) => {
    setIsGoing(true);
    void adopt(session).then(() => navigate(to, { replace: true }));
  };
  return (
    <Frame>
      <Icon of={IconCircleCheck} size="hero" tone="active" />
      <Title order={1} ta="center">
        {name} is set up
      </Title>
      <Box
        style={{
          display: 'flex',
          gap: 'var(--mantine-spacing-md)',
          flexWrap: 'wrap',
          justifyContent: 'center',
        }}
      >
        <Button
          size="xl"
          disabled={isGoing}
          onClick={() => {
            go('/admin/devices');
          }}
        >
          Add a device
        </Button>
        <Button
          size="xl"
          kind="quiet"
          disabled={isGoing}
          onClick={() => {
            go('/today');
          }}
        >
          Open the wall
        </Button>
      </Box>
    </Frame>
  );
}

/**
First time on a new household: the code the server printed, then who the first
parent is (a name and a PIN to make, or the parent's own PIN), then what this
screen is called. It reads nothing of the household, and keeps the session it
is given until the person moves on.
*/
export function SetupFlow({ onBack }: { onBack: () => void }) {
  const check = useCheckSetup();
  const finish = useFinishSetup();
  const [code, setCode] = useState<CodeDraft>({ setupCode: '' });
  const [next, setNext] = useState<SetupCheck['firstParent']>();
  const [parent, setParent] = useState<ParentDraft>({
    name: '',
    pin: '',
    deviceName: '',
    kind: 'wall',
  });
  const [done, setDone] = useState<Session>();
  const [deadCode, setDeadCode] = useState(false);

  if (done !== undefined) return <Done session={done} name={parent.deviceName} />;

  if (next === undefined) {
    let error: string | undefined;
    if (deadCode) error = DEAD_CODE;
    else if (check.error instanceof ApiError && check.error.status === TOO_MANY)
      error = waitWords(check.error);
    else if (check.error) error = 'That code does not work.';
    return (
      <Frame foot={<Back onBack={onBack} />}>
        <Card>
          <Form
            fields={codeFields}
            value={code}
            onChange={(draft) => {
              setDeadCode(false);
              setCode(draft);
            }}
            onSubmit={(draft) => {
              if (check.isPending) return;
              setDeadCode(false);
              check.mutate(draft.setupCode, {
                onSuccess: (answer) => {
                  setNext(answer.firstParent);
                },
              });
            }}
            submitLabel="Next"
            isBusy={check.isPending}
            error={error}
          >
            <Text tone="quiet">It is in the server log.</Text>
          </Form>
        </Card>
      </Frame>
    );
  }

  let error: string | undefined;
  if (finish.error instanceof ApiError) {
    if (finish.error.status === TOO_MANY) error = waitWords(finish.error);
    else if (finish.error.status === UNAUTHORIZED) error = 'Wrong PIN.';
    else error = finish.error.message;
  }
  return (
    <Frame
      foot={
        <Back
          onBack={() => {
            finish.reset();
            setNext(undefined);
          }}
        />
      }
    >
      <Card>
        <Form
          fields={next === 'new' ? newParentFields : existingParentFields}
          value={parent}
          onChange={setParent}
          onSubmit={(draft) => {
            if (finish.isPending || finish.isSuccess) return;
            finish.mutate(
              {
                setupCode: code.setupCode,
                ...(next === 'new' && { name: draft.name }),
                pin: draft.pin,
                deviceName: draft.deviceName,
                kind: draft.kind === 'browser' ? 'browser' : 'wall',
              },
              {
                onSuccess: setDone,
                onError: (failed) => {
                  // Five wrong PINs and the server kills the code: the next
                  // answer for it is the one 404.
                  if (!(failed instanceof ApiError && failed.status === NOT_FOUND)) {
                    return;
                  }

                  setDeadCode(true);
                  setNext(undefined);
                  finish.reset();
                },
              },
            );
          }}
          submitLabel="Set up"
          isBusy={finish.isPending || finish.isSuccess}
          error={error}
        />
      </Card>
    </Frame>
  );
}
