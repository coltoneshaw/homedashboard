import { Group, Stack } from '@mantine/core';
import { useRef, useState } from 'react';
import { PersonCell } from '@/shared/admin';
import { useFamily, useSession } from '@/shared/board';
import { Badge, Button, Callout, ConfirmDialog, DataTable, Form, Text, Title } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { QueryState } from '@/shared/ui/QueryState';
import { whenWords } from '@/lib/dates';
import type { Redemption, StarEntry, StarRules } from '@/lib/wire';
import { useRedemptions } from './api/useRedemptions';
import { useAdjustStars, useRefundRedemption, useSetStarRules } from './api/useStarEdits';
import { useStarBank } from './api/useStarBank';
import { useStarLedger } from './api/useStarLedger';
import { useStarRules } from './api/useStarRules';

const kindWords: Record<StarEntry['kind'], string> = {
  earn: 'Earned',
  undo: 'Undone',
  spend: 'Bought',
  spin: 'Spin',
  refund: 'Given back',
  adjust: 'Adjusted',
};

function useAdminPeople() {
  const family = useFamily();
  return family.people.map((person) => ({
    id: String(person.id),
    name: person.name,
    color: person.color,
  }));
}

/**
The sign the server's amount already carries, written for a ledger: "+3", "-20".
*/
function signed(amount: number): string {
  return amount > 0 ? `+${String(amount)}` : String(amount);
}

/**
One guard for a write: a second press before the first is answered sends nothing. The flag is set at once, because pending state reaches the screen a beat late.
*/
function useOnce() {
  const sending = useRef(false);
  return (send: (settled: { onSettled: () => void }) => void) => {
    if (sending.current) return;
    sending.current = true;
    send({
      onSettled: () => {
        sending.current = false;
      },
    });
  };
}

/**
The costs a spin can have: the server takes steps of 5 from 5 to 200.
*/
const spinCosts = Array.from({ length: 40 }, (_, index) => {
  const stars = String((index + 1) * 5);
  return { value: stars, label: stars };
});

interface CostDraft {
  spinCost: string;
}

/**
What a spin costs, kept in the star rules. The other two rules are sent back as the server holds them.
*/
export function SpinCost() {
  const rules = useStarRules();
  const save = useSetStarRules();
  const once = useOnce();
  const [draft, setDraft] = useState<CostDraft>();
  const fields: readonly FormField<CostDraft>[] = [
    { kind: 'select', key: 'spinCost', label: 'Stars a spin costs', options: spinCosts },
  ];
  return (
    <Stack gap="xs">
      <Title order={3}>Spin</Title>
      <QueryState query={rules} errorTitle="Could not load the spin cost">
        {(held: StarRules) => (
          <Form
            fields={fields}
            value={draft ?? { spinCost: String(held.spinCost) }}
            onChange={setDraft}
            error={save.error?.message}
            isBusy={save.isPending}
            submitLabel="Save"
            onSubmit={(done) => {
              once((settled) => {
                save.mutate(
                  { ...held, spinCost: Number(done.spinCost) },
                  {
                    ...settled,
                    onSuccess: () => {
                      setDraft(undefined);
                    },
                  },
                );
              });
            }}
          />
        )}
      </QueryState>
    </Stack>
  );
}

interface AdjustDraft {
  /**
  "add" or "take out".
  */
  way: string;
  /**
  Stars, always positive; the way gives the sign the server gets.
  */
  amount: number;
  note: string;
}

const freshAdjust: AdjustDraft = { way: 'add', amount: 1, note: '' };

/**
What the button will do, in the words of the form: "Add 5 stars", "Take out 1 star".
*/
function adjustWords(draft: AdjustDraft): string {
  const verb = draft.way === 'take' ? 'Take out' : 'Add';
  if (Number.isNaN(draft.amount)) return verb;
  return `${verb} ${String(draft.amount)} ${draft.amount === 1 ? 'star' : 'stars'}`;
}

const adjustFields: readonly FormField<AdjustDraft>[] = [
  {
    kind: 'select',
    key: 'way',
    label: 'What to do',
    options: [
      { value: 'add', label: 'Add' },
      { value: 'take', label: 'Take out' },
    ],
  },
  { kind: 'number', key: 'amount', label: 'How many stars', min: 1, max: 500 },
  {
    kind: 'text',
    key: 'note',
    label: 'Note',
    isRequired: true,
    pattern: /^[\s\S]{1,200}$/,
    patternError: 'Note can be 200 letters at most',
  },
];

/**
The family's bank as the server has it, and a form to put stars in or take them out with a note.
*/
export function AdjustBank() {
  const bank = useStarBank();
  const adjust = useAdjustStars();
  const once = useOnce();
  const [draft, setDraft] = useState<AdjustDraft>(freshAdjust);
  return (
    <Stack gap="xs">
      <Title order={3}>Star bank</Title>
      <QueryState query={bank} errorTitle="Could not load the star bank">
        {(held) => <Text>{`${String(held.balance)} stars in the bank`}</Text>}
      </QueryState>
      <Form
        fields={adjustFields}
        value={draft}
        onChange={setDraft}
        error={adjust.error?.message}
        isBusy={adjust.isPending}
        submitLabel={adjustWords(draft)}
        onSubmit={(done) => {
          once((settled) => {
            adjust.mutate(
              { amount: done.way === 'take' ? -done.amount : done.amount, note: done.note.trim() },
              {
                ...settled,
                onSuccess: () => {
                  setDraft(freshAdjust);
                },
              },
            );
          });
        }}
      />
    </Stack>
  );
}

/**
The ledger, newest first, every line as the server wrote it.
*/
export function Ledger() {
  const ledger = useStarLedger(50);
  const people = useAdminPeople();
  const timezone = useSession().data?.timezone ?? 'UTC';
  return (
    <Stack gap="xs">
      <Title order={3}>Ledger</Title>
      <QueryState query={ledger} errorTitle="Could not load the ledger">
        {({ entries }) => (
          <DataTable
            columns={[
              {
                header: 'When',
                cell: (entry: StarEntry) => whenWords(entry.at, timezone),
              },
              { header: 'What', cell: (entry) => kindWords[entry.kind] },
              {
                header: 'Who',
                cell: (entry) => (
                  <PersonCell
                    person={people.find((person) => person.id === String(entry.personId))}
                    nobody="Family"
                  />
                ),
              },
              {
                header: 'For',
                cell: (entry) => entry.note,
              },
              { header: 'Stars', cell: (entry) => signed(entry.amount) },
            ]}
            rows={entries}
            rowKey={(entry) => entry.id}
            minWidth={560}
            isStacking
            isDense
            empty="No stars have moved yet."
          />
        )}
      </QueryState>
    </Stack>
  );
}

/**
What the family bought or spun for, each of which a parent can give back.
*/
export function Choices() {
  const redemptions = useRedemptions(50);
  const refund = useRefundRedemption();
  const people = useAdminPeople();
  const timezone = useSession().data?.timezone ?? 'UTC';
  const once = useOnce();
  const [giving, setGiving] = useState<Redemption>();
  const who = people.find((person) => person.id === String(giving?.personId))?.name;
  const stars = giving?.cost ?? 0;
  const give = (redemption: Redemption) => {
    once((settled) => {
      refund.reset();
      refund.mutate(redemption.id, settled);
    });
    setGiving(undefined);
  };
  return (
    <Stack gap="xs">
      <Title order={3}>Choices</Title>
      {refund.error ? (
        <Callout kind="error" title="That was not given back">
          {refund.error.message}
        </Callout>
      ) : null}
      <QueryState query={redemptions} errorTitle="Could not load the choices">
        {({ redemptions: chosen }) => (
          <DataTable
            columns={[
              { header: 'Reward', cell: (each: Redemption) => each.title },
              {
                header: 'How',
                cell: (each) => (each.kind === 'spin' ? 'Spin' : 'Bought'),
              },
              {
                header: 'Who',
                cell: (each) => {
                  // A parent who chose it for a kid: "Fi, by Alex". A kid's own names her twice.
                  const doer =
                    each.doneById === each.personId
                      ? undefined
                      : people.find((person) => person.id === String(each.doneById));
                  return (
                    <Group gap="xs" wrap="nowrap">
                      <PersonCell
                        person={people.find((person) => person.id === String(each.personId))}
                        nobody="Nobody"
                      />
                      {doer === undefined ? null : <Text size="sm">{`by ${doer.name}`}</Text>}
                    </Group>
                  );
                },
              },
              { header: 'When', cell: (each) => whenWords(each.at, timezone) },
              { header: 'Stars', cell: (each) => each.cost },
              {
                header: 'Given back',
                cell: (each) => (each.isRefunded ? <Badge tone="plain">Given back</Badge> : null),
              },
            ]}
            rows={chosen}
            rowKey={(each) => each.id}
            minWidth={640}
            isStacking
            isDense
            empty="Nothing chosen yet."
            actions={(each) =>
              each.isRefunded ? null : (
                <Button
                  kind="soft"
                  aria-label={`Give back ${each.title}`}
                  disabled={refund.isPending}
                  onClick={() => {
                    setGiving(each);
                  }}
                >
                  Give back
                </Button>
              )
            }
          />
        )}
      </QueryState>
      <ConfirmDialog
        opened={giving !== undefined}
        onClose={() => {
          setGiving(undefined);
        }}
        title={`Give ${String(stars)} ${stars === 1 ? 'star' : 'stars'} back${who ? ` to ${who}` : ''} for ${giving?.title ?? ''}?`}
        confirmLabel="Give back"
        cancelLabel="Cancel"
        onConfirm={() => {
          if (giving) give(giving);
        }}
      >
        <Text>The stars go back in the bank.</Text>
      </ConfirmDialog>
    </Stack>
  );
}
