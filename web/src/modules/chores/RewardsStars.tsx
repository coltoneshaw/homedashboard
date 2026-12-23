import { Stack } from '@mantine/core';
import { useRef, useState } from 'react';
import { PersonCell } from '@/shared/admin';
import { useFamily, useSession } from '@/shared/board';
import { Badge, Button, Callout, DataTable, Form, Text, Title } from '@/shared/ds';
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

interface CostDraft {
  spinCost: number;
}

/**
What a spin costs, kept in the star rules. The other two rules are sent back as the server holds them.
*/
export function SpinCost() {
  const rules = useStarRules();
  const save = useSetStarRules();
  const [draft, setDraft] = useState<CostDraft>();
  const fields: readonly FormField<CostDraft>[] = [
    {
      kind: 'number',
      key: 'spinCost',
      label: 'Stars a spin costs',
      min: 5,
      max: 200,
    },
  ];
  return (
    <Stack gap="xs">
      <Title order={3}>Spin</Title>
      <QueryState query={rules} errorTitle="Could not load the spin cost">
        {(held: StarRules) => (
          <Form
            fields={fields}
            value={draft ?? { spinCost: held.spinCost }}
            onChange={setDraft}
            error={save.error?.message}
            isBusy={save.isPending}
            submitLabel="Save"
            onSubmit={(done) => {
              if (save.isPending) return;
              save.mutate(
                { ...held, spinCost: done.spinCost },
                {
                  onSuccess: () => {
                    setDraft(undefined);
                  },
                },
              );
            }}
          />
        )}
      </QueryState>
    </Stack>
  );
}

interface AdjustDraft {
  amount: number;
  note: string;
}

const adjustFields: readonly FormField<AdjustDraft>[] = [
  {
    kind: 'number',
    key: 'amount',
    label: 'Stars to add or take out',
    min: -500,
    max: 500,
  },
  { kind: 'text', key: 'note', label: 'Note', isRequired: true },
];

/**
The family's bank as the server has it, and a form to put stars in or take them out with a note.
*/
export function AdjustBank() {
  const bank = useStarBank();
  const adjust = useAdjustStars();
  const [draft, setDraft] = useState<AdjustDraft>({ amount: 1, note: '' });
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
        submitLabel="Adjust"
        onSubmit={(done) => {
          if (adjust.isPending) return;
          adjust.mutate(
            { amount: done.amount, note: done.note.trim() },
            {
              onSuccess: () => {
                setDraft({ amount: 1, note: '' });
              },
            },
          );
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
                cell: (entry) =>
                  [entry.source, entry.note].filter((part) => part !== '').join(', '),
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
  // A second tap before the first is answered is not sent: pending state reaches the screen a beat late.
  const sending = useRef(false);
  const give = (redemption: Redemption) => {
    if (sending.current) return;
    sending.current = true;
    refund.reset();
    refund.mutate(redemption.id, {
      onSettled: () => {
        sending.current = false;
      },
    });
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
                cell: (each) => (
                  <PersonCell
                    person={people.find((person) => person.id === String(each.personId))}
                    nobody="Nobody"
                  />
                ),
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
                    give(each);
                  }}
                >
                  Give back
                </Button>
              )
            }
          />
        )}
      </QueryState>
    </Stack>
  );
}
