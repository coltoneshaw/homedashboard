import { Box, SimpleGrid, Stack } from '@mantine/core';
import { useMediaQuery } from '@mantine/hooks';
import { useState } from 'react';
import type { SheetProperties } from '@/shared/board';
import { WidgetSlot } from '@/shared/board';
import { FlowBar, Form, Notice, Panel, Sheet, Steps, Text } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import type { MoneyCheckin } from '@/lib/wire';
import { type CheckinStep, checkinMonthName, checkinOpensAt, isCheckinStep } from './checkinNames';
import { useCheckin, useCheckinChanges } from './useCheckin';

/**
What each step is called and the tile that shows its figures. The figures belong to other tiles and are drawn through them.
*/
const STEPS: Record<CheckinStep, { title: string; widget: string; size: '2x1' | '2x2' }> = {
  goals: { title: 'Goals', widget: 'goals.summary', size: '2x1' },
  budget: { title: 'Budget', widget: 'money.budget', size: '2x2' },
  savings: { title: 'Savings', widget: 'money.savings', size: '2x2' },
  waiting: { title: 'Waiting', widget: 'money.waiting', size: '2x2' },
};

interface Draft {
  body: string;
}

function StepPage({
  checkin,
  step,
  isLast,
  onBack,
  onDone,
}: {
  checkin: MoneyCheckin;
  step: CheckinStep;
  isLast: boolean;
  onBack: (() => void) | undefined;
  onDone: (isFinished: boolean) => void;
}) {
  const { saveNote, finish } = useCheckinChanges(checkin.month);
  const saved = checkin.notes.find((note) => note.step === step)?.body ?? '';
  const last = checkin.last.find((note) => note.step === step);
  const [draft, setDraft] = useState<Draft>({ body: saved });
  const shape = STEPS[step];
  // Beside the figures the note field runs down to the foot bar; stacked it stays short.
  const isWide = useMediaQuery('(min-width: 62em)');
  const formId = `checkin-${step}`;
  // Next saves the note when it changed, and Finish saves it and then closes the month.
  const submit = async (value: Draft) => {
    if (value.body !== saved) await saveNote.mutateAsync({ step, body: value.body });
    if (isLast) await finish.mutateAsync(undefined);
    onDone(isLast);
  };
  return (
    <>
      <SimpleGrid cols={{ base: 1, md: 2 }} spacing="xl">
        <Panel kind="outlined" p="lg">
          <WidgetSlot widget={shape.widget} isEmbedded size={shape.size} />
        </Panel>
        <Stack gap="lg">
          {last === undefined ? null : (
            <Stack gap="xs">
              <Text size="sm" tone="quiet">
                Last month&apos;s note
              </Text>
              <Panel kind="fill" p="lg">
                <Text size="lg">{last.body}</Text>
              </Panel>
            </Stack>
          )}
          {checkin.readOnly ? (
            <Stack gap="xs">
              <Text size="sm" tone="quiet">
                Notes for next month
              </Text>
              <Text size="lg">{saved === '' ? 'No note.' : saved}</Text>
            </Stack>
          ) : (
            <Box data-note-field mah="55dvh" style={{ overflowY: 'auto' }}>
              <Form<Draft>
                formId={formId}
                isSubmittedFromBar
                fields={[
                  {
                    kind: 'textarea',
                    key: 'body',
                    label: 'Notes for next month',
                    placeholder: 'Type a note',
                    maxLength: 500,
                    rows: isWide ? 32 : 8,
                  },
                ]}
                value={draft}
                onChange={setDraft}
                onSubmit={submit}
              />
            </Box>
          )}
        </Stack>
      </SimpleGrid>
      {checkin.readOnly ? (
        <FlowBar
          {...(onBack && { onBack })}
          {...(!isLast && {
            next: 'Next',
            onNext: () => {
              onDone(false);
            },
          })}
        />
      ) : (
        <FlowBar
          {...(onBack && { onBack })}
          next={isLast ? 'Finish' : 'Next'}
          form={formId}
          isBusy={saveNote.isPending || finish.isPending}
        />
      )}
    </>
  );
}

function Walk({ checkin, onClose }: { checkin: MoneyCheckin; onClose: () => void }) {
  const [at, setAt] = useState(() => checkinOpensAt(checkin));
  const steps = checkin.steps.filter(isCheckinStep);
  const step = steps[at] ?? steps[0] ?? 'goals';
  const isLast = at >= steps.length - 1;
  return (
    <Stack gap="lg">
      <Steps labels={steps.map((name) => STEPS[name].title)} at={at} />
      {checkin.readOnly ? (
        <Notice
          kind="not-shown"
          title={checkin.finished ? 'This check-in is finished' : 'This month is over'}
        />
      ) : null}
      <StepPage
        key={step}
        checkin={checkin}
        step={step}
        isLast={isLast}
        onBack={
          at === 0
            ? undefined
            : () => {
                setAt(at - 1);
              }
        }
        onDone={(isFinished) => {
          if (isFinished) onClose();
          else setAt(at + 1);
        }}
      />
    </Stack>
  );
}

/**
The monthly check-in as a walk through four steps, each with its figures, last month's note and a note for next month.
*/
export function CheckinSheet({ subject, onClose }: SheetProperties) {
  const checkin = useCheckin();
  const title =
    checkin.data === undefined ? 'Check-in' : `Check-in, ${checkinMonthName(checkin.data.month)}`;
  return (
    <Sheet isOpen={subject !== undefined} onClose={onClose} title={title}>
      <QueryState query={checkin} errorTitle="Could not load the check-in">
        {(data) => <Walk key={data.month} checkin={data} onClose={onClose} />}
      </QueryState>
    </Sheet>
  );
}
