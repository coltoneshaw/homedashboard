import { Box } from '@mantine/core';
import { IconDeviceDesktop, IconDeviceMobile } from '@tabler/icons-react';
import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router';
import { ApiError } from '@/lib/api';
import { browserZone, zoneNames } from '@/lib/dates';
import type { SetupCheck } from '@/lib/wire';
import { useAdoptSession } from '@/shared/board';
import { Button, FlowBar, Form, Panel, personColours, Text, TextLink } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { Frame } from './ClaimFrame';
import { FlowFrame } from './FlowFrame';
import {
  forgetTyped,
  keepFirstTime,
  keepGoingOn,
  keepStep,
  keepTyped,
  wasOnDetails,
  readTyped,
} from './setupMemory';
import { useCheckSetup, useFinishSetup } from './useSetup';

const TOO_MANY = 429;
const PIN_TRIES = 5;
const UNAUTHORIZED = 401;
const NOT_FOUND = 404;
const UNPROCESSABLE = 422;
const PHONE_SHORT_SIDE = 600;
const NAME_LIMIT = 40;
const FORM = 'setup-step';

type Where = 'code' | 'household' | 'you' | 'existing';

interface CodeDraft {
  setupCode: string;
}

interface HouseholdDraft {
  householdName: string;
  timezone: string;
}

interface YouDraft {
  name: string;
  color: string;
  pin: string;
  pinAgain: string;
}

interface ExistingDraft {
  pin: string;
  deviceName: string;
  kind: string;
}

/**
A phone is the one screen that is never a wall: its short side is under 600
pixels whichever way it is held. A screen that cannot say (no size) stays Wall.
*/
function firstKind(): 'wall' | 'browser' {
  const short = Math.min(screen.width, screen.height);
  return short > 0 && short < PHONE_SHORT_SIDE ? 'browser' : 'wall';
}

const digits = /^\d{4,8}$/;
const PIN_WORDS = 'Not 4 to 8 digits.';

const codeFields: readonly FormField<CodeDraft>[] = [
  { kind: 'text', key: 'setupCode', label: 'Setup code from the server log', isRequired: true },
];

const householdFields: readonly FormField<HouseholdDraft>[] = [
  {
    kind: 'text',
    key: 'householdName',
    label: 'Name',
    isRequired: true,
    maxLength: NAME_LIMIT,
  },
  { kind: 'select', key: 'timezone', label: 'Time zone', options: zoneNames, isSearchable: true },
];

const youFields: readonly FormField<YouDraft>[] = [
  { kind: 'text', key: 'name', label: 'Your name', isRequired: true, maxLength: NAME_LIMIT },
  {
    kind: 'color',
    key: 'color',
    label: 'Your color',
    isRequired: true,
    swatches: personColours.map((color) => color.value),
    pattern: /^#[\da-f]{6}$/,
  },
  {
    kind: 'secret',
    key: 'pin',
    label: 'Your PIN',
    description: '4 to 8 digits',
    isRequired: true,
    pattern: digits,
    patternError: PIN_WORDS,
  },
  {
    kind: 'secret',
    key: 'pinAgain',
    label: 'PIN again',
    isRequired: true,
    pattern: digits,
    patternError: PIN_WORDS,
  },
];

const existingFields: readonly FormField<ExistingDraft>[] = [
  {
    kind: 'secret',
    key: 'pin',
    label: 'Parent PIN',
    isRequired: true,
    // Only checked, so a length says nothing here: a short one is a wrong try.
    pattern: /^\d{1,64}$/,
    patternError: 'Digits only.',
  },
  {
    kind: 'text',
    key: 'deviceName',
    label: 'Screen name',
    isRequired: true,
    maxLength: NAME_LIMIT,
  },
  {
    kind: 'select',
    key: 'kind',
    label: 'What it is',
    isBig: true,
    options: [
      { value: 'wall', label: 'Wall or tablet', icon: IconDeviceDesktop },
      { value: 'browser', label: 'Phone', icon: IconDeviceMobile },
    ],
  },
];

const DEAD_CODE = 'Code used up. A new one prints in the server log on the hour.';
const stepAt: Record<Where, number> = { code: 0, household: 1, you: 2, existing: 2 };

/**
A refusal of the setup code in plain words. A 429 says how long to wait.
*/
function waitWords(error: ApiError): string {
  const seconds = error.retryAfterSeconds;
  return seconds === undefined
    ? 'Too many tries. Try again in a few minutes.'
    : `Too many tries. Try again in ${String(Math.max(1, Math.ceil(seconds / 60)))} min.`;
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

/**
First time on a new household: the code the server printed, then (for a new
household) its name and time zone, then who the first parent is. The name, zone,
first name and color wait in this tab's memory until the setup call carries them;
the code and the PIN are never kept. A household that already has a parent asks
for that parent's PIN and this screen's name instead. When setup is sent the
session is adopted and the shell carries on with the family and this screen.
*/
export function SetupFlow({ onBack }: { onBack: () => void }) {
  const check = useCheckSetup();
  const finish = useFinishSetup();
  const adopt = useAdoptSession();
  const navigate = useNavigate();
  const [code, setCode] = useState<CodeDraft>({ setupCode: '' });
  const [firstParent, setFirstParent] = useState<SetupCheck['firstParent']>();
  const [at, setAt] = useState<Where>('code');
  const [isResumed] = useState(wasOnDetails);
  const [household, setHousehold] = useState<HouseholdDraft>(() => {
    const typed = readTyped();
    return { householdName: typed.householdName ?? '', timezone: typed.timezone ?? browserZone() };
  });
  const [you, setYou] = useState<YouDraft>(() => {
    const typed = readTyped();
    return {
      name: typed.name ?? '',
      color: typed.color ?? personColours[0].value,
      pin: '',
      pinAgain: '',
    };
  });
  const [existing, setExisting] = useState<ExistingDraft>({
    pin: '',
    deviceName: '',
    kind: firstKind(),
  });
  const [deadCode, setDeadCode] = useState(false);
  const [wrongPins, setWrongPins] = useState(0);
  // What the server said no with. The code and the PIN ride in one request
  // each: both writes are reset once they settle, so neither stays in the
  // mutation cache, and only the refusal is kept here.
  const [codeRefusal, setCodeRefusal] = useState<Error>();
  const [refusal, setRefusal] = useState<Error>();
  const [pinsDiffer, setPinsDiffer] = useState(false);

  const isOnDetails = at !== 'code';
  useEffect(() => {
    keepStep(isOnDetails ? 'details' : undefined);
  }, [isOnDetails]);
  useEffect(
    () => () => {
      keepStep(undefined);
    },
    [],
  );

  const forgetCode = () => {
    setCode({ setupCode: '' });
    setYou((was) => ({ ...was, pin: '', pinAgain: '' }));
    setExisting((was) => ({ ...was, pin: '' }));
    setWrongPins(0);
  };

  if (deadCode) {
    return (
      <Frame foot={<Back onBack={onBack} />}>
        <Panel kind="surface" p="xl">
          <Text mb="lg">{DEAD_CODE}</Text>
          <Button
            size="lg"
            onClick={() => {
              setDeadCode(false);
            }}
          >
            Get a new code
          </Button>
        </Panel>
      </Frame>
    );
  }

  const typedName = household.householdName.trim();
  const title = { code: 'Set up', household: 'Household', you: 'You', existing: 'Set up' }[at];
  // A refusal about one field sits on it; anything else is the form's.
  let error: string | undefined;
  const fieldErrors: Record<string, string> = {};
  if (at === 'code') {
    if (codeRefusal instanceof ApiError && codeRefusal.status === TOO_MANY)
      error = waitWords(codeRefusal);
    else if (codeRefusal instanceof ApiError) error = codeRefusal.sentence;
    else if (codeRefusal) error = 'Could not reach the server.';
  } else if (refusal instanceof ApiError) {
    // What the refusal is about comes from its type or its field, never from its words.
    const { status, problemType, field, sentence } = refusal;
    if (problemType === 'color_taken') fieldErrors['color'] = sentence;
    else if (status === UNPROCESSABLE && field === 'body.householdName')
      fieldErrors['householdName'] = sentence;
    else error = status === UNAUTHORIZED ? 'Wrong PIN.' : sentence;
  }
  if (pinsDiffer) fieldErrors['pinAgain'] = 'PINs do not match.';
  const errors = Object.keys(fieldErrors).length > 0 ? { fieldErrors } : {};

  const sendNew = () => {
    if (finish.isPending) return;
    setRefusal(undefined);
    finish.mutate(
      {
        setupCode: code.setupCode,
        householdName: typedName,
        timezone: household.timezone,
        name: you.name.trim(),
        color: you.color,
        pin: you.pin,
        deviceName: firstKind() === 'browser' ? 'Phone' : 'Wall',
        kind: firstKind(),
      },
      { onSuccess: arrive, onError: refused },
    );
  };
  const sendExisting = () => {
    if (finish.isPending) return;
    setRefusal(undefined);
    finish.mutate(
      {
        setupCode: code.setupCode,
        pin: existing.pin,
        deviceName: existing.deviceName,
        kind: existing.kind === 'browser' ? 'browser' : 'wall',
      },
      { onSuccess: arrive, onError: refused },
    );
  };
  function arrive(answer: Parameters<typeof adopt>[0]) {
    finish.reset();
    forgetTyped();
    forgetCode();
    keepFirstTime(false);
    // A household that was just made goes on to the family; one that already existed is set up.
    if (firstParent === 'new') keepGoingOn(true);
    void adopt(answer).then(() => {
      if (firstParent !== 'new') void navigate('/today', { replace: true });
    });
  }
  function refused(failed: Error) {
    finish.reset();
    setYou((was) => ({ ...was, pin: '', pinAgain: '' }));
    setExisting((was) => ({ ...was, pin: '' }));
    const status = failed instanceof ApiError ? failed.status : 0;
    // A refusal about the household's name or zone goes back to that step.
    if (
      status === UNPROCESSABLE &&
      failed instanceof ApiError &&
      failed.field === 'body.householdName'
    ) {
      setRefusal(failed);
      setAt('household');
      return;
    }
    setRefusal(failed);
    const tries = status === UNAUTHORIZED ? wrongPins + 1 : wrongPins;
    setWrongPins(tries);
    // Five wrong PINs kill the code, and the sixth try meets the address limit
    // first: a 429 here is the same dead code. So is a 404: the code lapsed or
    // was killed from another address.
    const isDead = status === TOO_MANY || status === NOT_FOUND;
    if (!isDead && tries < PIN_TRIES) return;
    forgetCode();
    setDeadCode(true);
    setAt('code');
    setFirstParent(undefined);
    setRefusal(undefined);
  }

  let form;
  let back: () => void = () => {
    setRefusal(undefined);
    setPinsDiffer(false);
    setAt(at === 'you' ? 'household' : 'code');
  };
  switch (at) {
    case 'code': {
      back = onBack;
      form = (
        <Form
          formId={FORM}
          isSubmittedFromBar
          fields={codeFields}
          value={code}
          onChange={setCode}
          onSubmit={(draft) => {
            if (check.isPending) return;
            setCodeRefusal(undefined);
            check.mutate(draft.setupCode, {
              onSuccess: (answer) => {
                check.reset();
                setFirstParent(answer.firstParent);
                setAt(answer.firstParent === 'new' ? 'household' : 'existing');
              },
              onError: (failed) => {
                check.reset();
                setCodeRefusal(failed);
              },
            });
          }}
          isBusy={check.isPending}
          error={error}
        >
          {isResumed && !code.setupCode ? (
            <Text tone="quiet">Type the setup code again.</Text>
          ) : null}
        </Form>
      );

      break;
    }
    case 'household': {
      form = (
        <Form
          formId={FORM}
          isSubmittedFromBar
          fields={householdFields}
          value={household}
          onChange={(next) => {
            if (refusal) setRefusal(undefined);
            setHousehold(next);
          }}
          onSubmit={(draft) => {
            keepTyped({ householdName: draft.householdName.trim(), timezone: draft.timezone });
            setRefusal(undefined);
            setAt('you');
          }}
          error={error}
          {...errors}
        />
      );

      break;
    }
    case 'you': {
      form = (
        <Form
          formId={FORM}
          isSubmittedFromBar
          fields={youFields}
          value={you}
          onChange={(next) => {
            if (refusal) setRefusal(undefined);
            setPinsDiffer(false);
            setYou(next);
          }}
          onSubmit={(draft) => {
            keepTyped({ name: draft.name.trim(), color: draft.color });
            if (draft.pin !== draft.pinAgain) {
              setPinsDiffer(true);
              return;
            }
            sendNew();
          }}
          isBusy={finish.isPending}
          error={error}
          {...errors}
        />
      );

      break;
    }
    case 'existing': {
      form = (
        <Form
          formId={FORM}
          isSubmittedFromBar
          fields={existingFields}
          value={existing}
          onChange={(next) => {
            if (refusal) setRefusal(undefined);
            setExisting(next);
          }}
          onSubmit={sendExisting}
          isBusy={finish.isPending}
          error={error}
        />
      );
      break;
    }
  }

  const isLast = at === 'you' || at === 'existing';
  return (
    <>
      <FlowFrame
        {...(firstParent !== 'existing' && at !== 'existing' && { at: stepAt[at] })}
        {...(at === 'you' && typedName !== '' && { householdName: typedName })}
        title={title}
      >
        <Box>{form}</Box>
      </FlowFrame>
      <FlowBar
        form={FORM}
        next={isLast ? 'Set up' : 'Next'}
        isBusy={check.isPending || finish.isPending}
        onBack={() => {
          back();
        }}
      />
    </>
  );
}
