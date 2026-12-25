import { Box, Group, Stack } from '@mantine/core';
import {
  IconCircleCheck,
  IconDeviceDesktop,
  IconDeviceMobile,
  IconMoodKid,
  IconUser,
} from '@tabler/icons-react';
import type { UseQueryResult } from '@tanstack/react-query';
import { useState } from 'react';
import type { ReactNode } from 'react';
import { ApiError } from '@/lib/api';
import { browserZone, zoneNames } from '@/lib/dates';
import type { Person, Session } from '@/lib/wire';
import {
  Badge,
  Button,
  Callout,
  FlowBar,
  Form,
  Icon,
  PersonAvatar,
  Panel,
  personColours,
  Text,
} from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { FlowFrame } from './FlowFrame';
import { isGoingOn, keepGoingOn } from './setupMemory';
import {
  useAddPerson,
  useSaveSetup,
  useSetPersonPin,
  useSetupDevices,
  useSetupPeople,
  useUpdateScreen,
} from './useOnboarding';

const NAME_LIMIT = 40;
const FORM = 'onboarding-step';
const digits = /^\d{4,8}$/;

type Step = 'household' | 'family' | 'screen' | 'done';

function markOf(isDone: boolean, isNext: boolean): string {
  if (isDone) return 'Done';
  return isNext ? 'Next' : 'Not yet';
}

/**
What a read the step needs shows while it waits and when it fails: words and a retry.
*/
function Asked<T>({
  query,
  title,
  children,
}: {
  query: UseQueryResult<T>;
  title: string;
  children: (data: T) => ReactNode;
}) {
  if (query.isError) {
    return (
      <Callout kind="error" title={title}>
        {query.error.message}
        <Box mt="sm">
          <Button
            kind="quiet"
            onClick={() => {
              void query.refetch();
            }}
          >
            Try again
          </Button>
        </Box>
      </Callout>
    );
  }
  if (query.isPending) return <Text role="status">Loading</Text>;
  return children(query.data);
}

function sentenceOf(error: Error | null): string | undefined {
  if (!error) return undefined;
  return error instanceof ApiError ? error.sentence : error.message;
}

interface HouseholdDraft {
  householdName: string;
  timezone: string;
}

const householdFields: readonly FormField<HouseholdDraft>[] = [
  { kind: 'text', key: 'householdName', label: 'Name', isRequired: true, maxLength: NAME_LIMIT },
  { kind: 'select', key: 'timezone', label: 'Time zone', options: zoneNames, isSearchable: true },
];

function HouseholdStep({ session }: { session: Session }) {
  const save = useSaveSetup();
  const [draft, setDraft] = useState<HouseholdDraft>({
    householdName: session.householdName ?? '',
    timezone: session.timezone === '' ? browserZone() : session.timezone,
  });
  const isRefused = save.error instanceof ApiError && save.error.field === 'body.householdName';
  return (
    <>
      <FlowFrame at={1} householdName={session.householdName} title="Household">
        <Form
          formId={FORM}
          isSubmittedFromBar
          fields={householdFields}
          value={draft}
          onChange={(next) => {
            save.reset();
            setDraft(next);
          }}
          onSubmit={(given) => {
            save.mutate({
              householdName: given.householdName.trim(),
              timezone: given.timezone,
              onboardingStep: 'family',
            });
          }}
          isBusy={save.isPending}
          {...(isRefused
            ? { fieldErrors: { householdName: sentenceOf(save.error) ?? '' } }
            : { error: sentenceOf(save.error) })}
        />
      </FlowFrame>
      <FlowBar form={FORM} next="Next" isBusy={save.isPending} />
    </>
  );
}

interface PersonDraft {
  name: string;
  color: string;
  role: string;
  pin: string;
}

function familyFields(
  taken: readonly { color: string; name: string }[],
): readonly FormField<PersonDraft>[] {
  return [
    { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: NAME_LIMIT },
    {
      kind: 'color',
      key: 'color',
      label: 'Color',
      isRequired: true,
      swatches: personColours.map((color) => color.value),
      taken,
      pattern: /^#[\da-f]{6}$/,
    },
    {
      kind: 'select',
      key: 'role',
      label: 'Who',
      isBig: true,
      options: [
        { value: 'parent', label: 'Parent', icon: IconUser },
        { value: 'kid', label: 'Kid', icon: IconMoodKid },
      ],
    },
    {
      kind: 'secret',
      key: 'pin',
      label: 'PIN',
      description: '4 to 8 digits',
      pattern: digits,
      patternError: 'Not 4 to 8 digits.',
      isShown: (draft) => draft.role === 'parent',
    },
  ];
}

function nextBlank(people: readonly Person[]): PersonDraft {
  const used = new Set(people.map((person) => person.color));
  const parents = people.filter((person) => person.role === 'parent').length;
  return {
    name: '',
    color: personColours.find((color) => !used.has(color.value))?.value ?? personColours[0].value,
    role: parents <= 1 ? 'parent' : 'kid',
    pin: '',
  };
}

function FamilyStep({ session }: { session: Session }) {
  const people = useSetupPeople();
  const add = useAddPerson();
  const savePin = useSetPersonPin();
  const move = useSaveSetup();
  const [draft, setDraft] = useState<PersonDraft>();
  const [isOpened, setOpened] = useState(false);
  const [failure, setFailure] = useState<Error>();
  const list = people.data?.people;
  const shown = draft ?? (list ? nextBlank(list) : undefined);
  const hasForm = list !== undefined && (list.length < 3 || isOpened);
  const send = (given: PersonDraft) => {
    setFailure(undefined);
    add.mutate(
      {
        name: given.name.trim(),
        initial: given.name.trim().slice(0, 1).toUpperCase(),
        color: given.color,
        role: given.role === 'parent' ? 'parent' : 'kid',
        sortOrder: (list?.length ?? 0) + 1,
        active: true,
      },
      {
        onSuccess: (person) => {
          if (given.role === 'parent' && given.pin !== '') {
            savePin.mutate(
              { id: person.id, pin: given.pin },
              {
                onSuccess: () => {
                  setDraft(undefined);
                  setOpened(false);
                },
                onError: (failed) => {
                  setFailure(failed);
                  setDraft(undefined);
                },
                // The PIN leaves the mutation's state the moment the request settles.
                onSettled: () => {
                  savePin.reset();
                },
              },
            );
          } else {
            setDraft(undefined);
            setOpened(false);
          }
        },
        onError: (failed) => {
          setFailure(failed);
          // A refused add keeps what was typed, except the PIN.
          setDraft({ ...given, pin: '' });
        },
      },
    );
  };
  const taken = (list ?? []).map((person) => ({ color: person.color, name: person.name }));
  let fieldErrors: Record<string, string> = {};
  let error: string | undefined;
  if (failure instanceof ApiError && failure.problemType === 'color_taken') {
    fieldErrors = { color: failure.sentence };
  } else if (failure instanceof ApiError && failure.problemType === 'name_taken') {
    fieldErrors = { name: failure.sentence };
  } else error = sentenceOf(failure ?? null);
  const isOnlyYou = list !== undefined && list.length <= 1;
  return (
    <>
      <FlowFrame at={3} householdName={session.householdName} title="Family" isWide>
        <Asked query={people} title="Could not load the family">
          {(found) => (
            <Group align="flex-start" gap="xl" wrap="wrap">
              <Stack gap="sm" flex="1 1 18em" miw={0}>
                <Text kind="label">Added</Text>
                {found.people.map((person) => (
                  <Group key={person.id} gap="sm" wrap="nowrap">
                    <PersonAvatar name={person.name} color={person.color} />
                    <Text kind="strong" flex={1}>
                      {person.name}
                      {person.id === session.personId ? ' (you)' : ''}
                    </Text>
                    <Badge>{person.role === 'parent' ? 'Parent' : 'Kid'}</Badge>
                  </Group>
                ))}
              </Stack>
              <Box flex="1 1 18em" miw={0}>
                {hasForm && shown ? (
                  <Form
                    fields={familyFields(taken)}
                    value={shown}
                    onChange={(next) => {
                      setFailure(undefined);
                      setDraft(next);
                    }}
                    onSubmit={send}
                    submitLabel="Add"
                    isBusy={add.isPending || savePin.isPending}
                    error={error}
                    fieldErrors={fieldErrors}
                  />
                ) : (
                  <Button
                    kind="quiet"
                    onClick={() => {
                      setOpened(true);
                    }}
                  >
                    Add another
                  </Button>
                )}
              </Box>
            </Group>
          )}
        </Asked>
        {move.isError ? (
          <Callout kind="error" title="That did not work">
            {move.error.message}
          </Callout>
        ) : null}
      </FlowFrame>
      <FlowBar
        onBack={() => {
          move.mutate({ onboardingStep: 'household' });
        }}
        {...(isOnlyYou
          ? {
              onSkip: () => {
                move.mutate({ onboardingStep: 'screen' });
              },
            }
          : {
              next: 'Next',
              onNext: () => {
                move.mutate({ onboardingStep: 'screen' });
              },
            })}
        isBusy={move.isPending}
      />
    </>
  );
}

interface ScreenDraft {
  name: string;
  kind: string;
}

const screenFields: readonly FormField<ScreenDraft>[] = [
  { kind: 'text', key: 'name', label: 'Name', isRequired: true, maxLength: NAME_LIMIT },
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

function ScreenStep({ session, onSaved }: { session: Session; onSaved: () => void }) {
  const devices = useSetupDevices();
  const update = useUpdateScreen();
  const move = useSaveSetup();
  const mine = devices.data?.devices.find((device) => device.id === session.deviceId);
  const [draft, setDraft] = useState<ScreenDraft>();
  const shown = draft ?? (mine ? { name: mine.name, kind: mine.kind } : undefined);
  const fieldErrors =
    update.error instanceof ApiError && update.error.problemType === 'device_name_taken'
      ? { name: update.error.sentence }
      : undefined;
  return (
    <>
      <FlowFrame at={4} householdName={session.householdName} title="This screen">
        <Asked query={devices} title="Could not load this screen">
          {() =>
            mine === undefined || shown === undefined ? (
              <Text role="status">Loading</Text>
            ) : (
              <Form
                formId={FORM}
                isSubmittedFromBar
                fields={screenFields}
                value={shown}
                onChange={(next) => {
                  update.reset();
                  setDraft(next);
                }}
                onSubmit={(given) => {
                  update.mutate(
                    {
                      id: mine.id,
                      name: given.name.trim(),
                      kind: given.kind === 'browser' ? 'browser' : 'wall',
                      layoutMode: mine.layoutMode,
                      colorScheme: mine.colorScheme,
                    },
                    {
                      onSuccess: onSaved,
                    },
                  );
                }}
                isBusy={update.isPending}
                {...(fieldErrors
                  ? { fieldErrors }
                  : { error: sentenceOf(update.error) ?? sentenceOf(move.error) })}
              />
            )
          }
        </Asked>
      </FlowFrame>
      <FlowBar
        form={FORM}
        next="Next"
        isBusy={update.isPending}
        isDisabled={mine === undefined}
        onBack={() => {
          move.mutate({ onboardingStep: 'family' });
        }}
      />
    </>
  );
}

function DoneStep({ session }: { session: Session }) {
  const finish = useSaveSetup();
  // "Setup is finished and stays finished" is the answer to a second try: the wall is next, with no error.
  const isRefusedAsDone =
    finish.error instanceof ApiError && finish.error.problemType === 'onboarding_done';
  const name = session.householdName ?? 'The household';
  const isRetry = !isRefusedAsDone && finish.isError;
  return (
    <FlowFrame
      householdName={session.householdName}
      title={`${name} is set up`}
      label="Done"
      above={<Icon of={IconCircleCheck} size="hero" tone="active" />}
    >
      <Stack gap="md">
        {doneLines.map((line, index) => (
          <Group key={line} gap="md" wrap="nowrap" align="center">
            <Box
              aria-hidden
              style={{
                flex: 'none',
                width: '2em',
                height: '2em',
                borderRadius: '50%',
                display: 'grid',
                placeItems: 'center',
                background: 'var(--mantine-color-text)',
                color: 'var(--mantine-color-body)',
                fontWeight: 700,
              }}
            >
              {index + 1}
            </Box>
            <Text>{line}</Text>
          </Group>
        ))}
        {isRetry ? (
          <Callout kind="error" title="That did not work">
            {finish.error.message}
          </Callout>
        ) : null}
        <Button
          fullWidth
          loading={finish.isPending}
          onClick={() => {
            keepGoingOn(false);
            finish.mutate({ onboardingStep: 'done' });
          }}
        >
          {isRetry ? 'Try again' : 'Open the wall'}
        </Button>
      </Stack>
    </FlowFrame>
  );
}

const doneLines = [
  'Tap your face on the wall to sign in.',
  'Add another screen in Admin, Devices.',
  'Change any of this in Admin.',
];

const resumeSteps: readonly { step: Step | 'you'; label: string }[] = [
  { step: 'household', label: 'Household' },
  { step: 'you', label: 'You' },
  { step: 'family', label: 'Family' },
  { step: 'screen', label: 'This screen' },
];

const order: readonly string[] = ['household', 'you', 'family', 'screen'];

function ResumeList({
  session,
  step,
  onContinue,
  onLater,
}: {
  session: Session;
  step: Step;
  onContinue: () => void;
  onLater: () => void;
}) {
  const next = order.indexOf(step === 'done' ? 'screen' : step);
  return (
    <>
      <FlowFrame householdName={session.householdName} title="Finish setting up">
        <Stack gap="sm">
          {resumeSteps.map((one, index) => {
            const isDone = index < next;
            const isNext = index === next;
            return (
              <Panel key={one.step} kind={isNext ? 'accent' : 'outlined'} p="sm">
                <Group justify="space-between" wrap="nowrap">
                  <Text kind={isNext ? 'strong' : 'body'}>{one.label}</Text>
                  <Text tone="quiet">{markOf(isDone, isNext)}</Text>
                </Group>
              </Panel>
            );
          })}
        </Stack>
      </FlowFrame>
      <FlowBar onBack={onLater} backLabel="Later" next="Continue" onNext={onContinue} />
    </>
  );
}

/**
What a parent sees while setup is not finished: the steps after sign-in (the
household's name if it is still missing, the family, this screen, done), and for
a parent who left partway, the list of what is left first. Which step it is
comes from the session, and each Next moves it on the server, so the next
sign-in, on any screen, picks up where it stopped. Later hands the screen back
to the wall.
*/
export function OnboardingFlow({ session, onLater }: { session: Session; onLater: () => void }) {
  type Stage = Step | 'resume' | 'finished';
  const step: Step = session.onboardingStep ?? 'household';
  const [stage, setStage] = useState<Stage>(() => (isGoingOn() ? step : 'resume'));
  const [isScreenSaved, setScreenSaved] = useState(false);
  if (stage === 'resume') {
    return (
      <ResumeList
        session={session}
        step={step}
        onContinue={() => {
          keepGoingOn(true);
          setStage(step);
        }}
        onLater={() => {
          keepGoingOn(false);
          onLater();
        }}
      />
    );
  }
  if (isScreenSaved) return <DoneStep session={session} />;
  if (step === 'household') return <HouseholdStep session={session} />;
  if (step === 'family') return <FamilyStep session={session} />;
  return (
    <ScreenStep
      session={session}
      onSaved={() => {
        setScreenSaved(true);
      }}
    />
  );
}
