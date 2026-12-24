import { Box } from '@mantine/core';
import { IconCircleCheck } from '@tabler/icons-react';
import { useEffect, useState } from 'react';
import type { ReactNode } from 'react';
import { useNavigate } from 'react-router';
import { ApiError } from '@/lib/api';
import { browserZone, zoneNames } from '@/lib/dates';
import type { Session, SetupCheck } from '@/lib/wire';
import { useAdoptSession } from '@/shared/board';
import { Button, Form, Icon, Panel, personColours, Text, TextLink, Title } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { Frame } from './ClaimFrame';
import { keepFirstTime, keepStep, wasOnDetails } from './setupMemory';
import { useCheckSetup, useFinishSetup } from './useSetup';

const TOO_MANY = 429;
const PIN_TRIES = 5;
const UNAUTHORIZED = 401;
const NOT_FOUND = 404;
const CONFLICT = 409;
const UNPROCESSABLE = 422;
const PHONE_SHORT_SIDE = 600;

interface CodeDraft {
  setupCode: string;
}

interface ParentDraft {
  name: string;
  pin: string;
  deviceName: string;
  kind: string;
  color: string;
  timezone: string;
}

/**
A phone is the one screen that is never a wall: its short side is under 600
pixels whichever way it is held. A screen that cannot say (no size) stays Wall.
*/
function firstKind(): 'wall' | 'browser' {
  const short = Math.min(screen.width, screen.height);
  return short > 0 && short < PHONE_SHORT_SIDE ? 'browser' : 'wall';
}

const colours = personColours.map((colour) => colour.value);

const kinds = [
  { value: 'wall', label: 'Wall' },
  { value: 'browser', label: 'Browser' },
];

const digits = /^\d{4,8}$/;

const codeFields: readonly FormField<CodeDraft>[] = [
  { kind: 'text', key: 'setupCode', label: 'Setup code from the server log', isRequired: true },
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
    patternError: 'Not 4 to 8 digits.',
  },
  {
    kind: 'color',
    key: 'color',
    label: 'Your color',
    isRequired: true,
    swatches: colours,
    pattern: /^#[\da-f]{6}$/,
  },
  {
    kind: 'select',
    key: 'timezone',
    label: 'Time zone',
    options: zoneNames,
    isSearchable: true,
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
    patternError: 'Not 4 to 8 digits.',
  },
  { kind: 'text', key: 'deviceName', label: 'Screen name', isRequired: true },
  { kind: 'select', key: 'kind', label: 'Kind', options: kinds },
];

const DEAD_CODE = 'Code used up. A new one prints in the server log on the hour.';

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
    keepFirstTime(false);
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
  const [parent, setParent] = useState<ParentDraft>(() => ({
    name: '',
    pin: '',
    deviceName: '',
    kind: firstKind(),
    color: personColours[0].value,
    timezone: browserZone(),
  }));
  const [done, setDone] = useState<Session>();
  const [isResumed] = useState(wasOnDetails);
  const isOnDetails = next !== undefined;
  useEffect(() => {
    keepStep(isOnDetails ? 'details' : undefined);
  }, [isOnDetails]);
  useEffect(
    () => () => {
      keepStep(undefined);
    },
    [],
  );
  const [deadCode, setDeadCode] = useState(false);
  const [wrongPins, setWrongPins] = useState(0);
  // What the server said no with. The code and the PIN ride in one request
  // each: both writes are reset once they settle, so neither stays in the
  // mutation cache, and only the refusal is kept here.
  const [codeRefusal, setCodeRefusal] = useState<Error>();
  const [refusal, setRefusal] = useState<Error>();

  if (done !== undefined) return <Done session={done} name={parent.deviceName} />;

  if (deadCode) {
    return (
      <Frame foot={<Back onBack={onBack} />}>
        <Card>
          <Text mb="lg">{DEAD_CODE}</Text>
          <Button
            size="lg"
            onClick={() => {
              setDeadCode(false);
            }}
          >
            Get a new code
          </Button>
        </Card>
      </Frame>
    );
  }

  if (next === undefined) {
    let error: string | undefined;
    if (codeRefusal instanceof ApiError && codeRefusal.status === TOO_MANY)
      error = waitWords(codeRefusal);
    else if (codeRefusal) error = 'Wrong code.';
    return (
      <Frame foot={<Back onBack={onBack} />}>
        <Card>
          <Form
            fields={codeFields}
            value={code}
            onChange={setCode}
            onSubmit={(draft) => {
              if (check.isPending) return;
              setCodeRefusal(undefined);
              check.mutate(draft.setupCode, {
                onSuccess: (answer) => {
                  check.reset();
                  setNext(answer.firstParent);
                },
                onError: (failed) => {
                  check.reset();
                  setCodeRefusal(failed);
                },
              });
            }}
            submitLabel="Next"
            isBusy={check.isPending}
            error={error}
          >
            {isResumed && !code.setupCode ? (
              <Text tone="quiet">Type the setup code again.</Text>
            ) : null}
          </Form>
        </Card>
      </Frame>
    );
  }

  const emptyCode = () => {
    setCode({ setupCode: '' });
    setParent((was) => ({ ...was, pin: '' }));
    setWrongPins(0);
  };

  let error: string | undefined;
  // A refusal about the color or the zone sits on that field; anything else is the form's.
  let fieldErrors: Record<string, string> | undefined;
  if (refusal instanceof ApiError) {
    const { status, message } = refusal;
    if (status === CONFLICT && /color/i.test(message)) fieldErrors = { color: message };
    else if (status === UNPROCESSABLE && /zone/i.test(message)) fieldErrors = { timezone: message };
    else error = status === UNAUTHORIZED ? 'Wrong PIN.' : message;
  }
  return (
    <Frame
      foot={
        <Back
          onBack={() => {
            setRefusal(undefined);
            emptyCode();
            setNext(undefined);
          }}
        />
      }
    >
      <Card>
        <Form
          fields={next === 'new' ? newParentFields : existingParentFields}
          value={parent}
          onChange={(next) => {
            // Changing the field that was refused clears what it said.
            if (fieldErrors) setRefusal(undefined);
            setParent(next);
          }}
          onSubmit={(draft) => {
            if (finish.isPending) return;
            setRefusal(undefined);
            finish.mutate(
              {
                setupCode: code.setupCode,
                ...(next === 'new' && {
                  name: draft.name,
                  color: draft.color,
                  ...(draft.timezone !== '' && { timezone: draft.timezone }),
                }),
                pin: draft.pin,
                deviceName: draft.deviceName,
                kind: draft.kind === 'browser' ? 'browser' : 'wall',
              },
              {
                onSuccess: (answer) => {
                  finish.reset();
                  setParent((was) => ({ ...was, pin: '' }));
                  setCode({ setupCode: '' });
                  setDone(answer);
                },
                onError: (failed) => {
                  finish.reset();
                  setRefusal(failed);
                  setParent((was) => ({ ...was, pin: '' }));
                  const status = failed instanceof ApiError ? failed.status : 0;
                  const tries = status === UNAUTHORIZED ? wrongPins + 1 : wrongPins;
                  setWrongPins(tries);
                  // Five wrong PINs kill the code, and the sixth try meets the
                  // address limit first: a 429 here is the same dead code. So is a
                  // 404: the code lapsed or was killed from another address.
                  const isDead = status === TOO_MANY || status === NOT_FOUND;
                  if (!isDead && tries < PIN_TRIES) return;
                  emptyCode();
                  setDeadCode(true);
                  setNext(undefined);
                  setRefusal(undefined);
                },
              },
            );
          }}
          submitLabel="Set up"
          isBusy={finish.isPending}
          error={error}
          {...(fieldErrors && { fieldErrors })}
        />
      </Card>
    </Frame>
  );
}
