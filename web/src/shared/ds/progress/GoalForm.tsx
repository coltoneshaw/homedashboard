import {
  Checkbox,
  Chip,
  Group,
  NativeSelect,
  NumberInput,
  SegmentedControl,
  Stack,
  TextInput,
} from '@mantine/core';
import { useState } from 'react';
import { Button } from '../base/Button';
import { Dialog } from '../base/Dialog';
import { Text } from '../base/Text';
import type { GoalStatusName } from './GoalStatus';
import { goalTypes } from './goalTypes';
import type { GoalLinkOption, GoalTypeId } from './goalTypes';

type Kind = GoalTypeId;

const statuses = [
  { value: 'on-track', label: 'On track' },
  { value: 'push', label: 'Needs a push' },
  { value: 'behind', label: 'Behind' },
  { value: 'done', label: 'Done' },
] as const satisfies readonly { value: GoalStatusName; label: string }[];

/**
What the form hands back. What each number means depends on the kind.
*/
interface GoalFormValues {
  title: string;
  pillar: string;
  ownerIds: readonly number[];
  kind: Kind;
  /**
  number: the target. plan: how many steps. countdown: how many days.
  */
  amount: number;
  /**
  number: what is counted. plan: what a step is measured in. countdown: what it leads to.
  */
  unit: string;
  /**
  rhythm: how often.
  */
  per: 'week' | 'month';
  /**
  When it is due, in words: "By March". Empty when it has no date.
  */
  due: string;
  /**
  Why it matters. Empty when nothing was written.
  */
  why: string;
  status: GoalStatusName;
  /**
  What the goal follows, so it keeps itself up. Empty when the family keeps it up by hand.
  */
  linkId: string;
}

interface GoalFormProperties {
  isOpen: boolean;
  onClose: () => void;
  people: readonly { id: number; name: string }[];
  pillars: readonly string[];
  /**
  The goal being edited. Its kind cannot be changed, so those fields are hidden.
  */
  editing?: {
    title: string;
    pillar: string;
    ownerIds: readonly number[];
    status: GoalStatusName;
    due?: string;
    why?: string;
  };
  /**
  Who is ticked to start with when adding.
  */
  startOwnerIds?: readonly number[];
  /**
  Things on the dashboard a new goal could follow instead of being kept up by hand.
  */
  links?: readonly GoalLinkOption[];
  onSave: (values: GoalFormValues) => void;
}

function Fields({
  people,
  pillars,
  editing,
  startOwnerIds = [],
  links = [],
  onSave,
}: Omit<GoalFormProperties, 'isOpen' | 'onClose'>) {
  const [title, setTitle] = useState(editing?.title ?? '');
  const [pillar, setPillar] = useState(editing?.pillar ?? pillars[0] ?? '');
  const [ownerIds, setOwnerIds] = useState<readonly number[]>(editing?.ownerIds ?? startOwnerIds);
  const [kind, setKind] = useState<Kind>('number');
  const [amount, setAmount] = useState<number | string>(10);
  const [unit, setUnit] = useState('');
  const [per, setPer] = useState<'week' | 'month'>('week');
  const [due, setDue] = useState(editing?.due ?? '');
  const [why, setWhy] = useState(editing?.why ?? '');
  const [status, setStatus] = useState<GoalStatusName>(editing?.status ?? 'on-track');
  const [linkId, setLinkId] = useState('');
  const type = goalTypes.find((each) => each.id === kind);
  const followable = links.filter((link) => link.type === kind);
  // A goal that follows something gets its numbers from there, so it asks for none.
  const asks = linkId === '' ? type : undefined;
  const amountLabel = asks && 'amount' in asks ? asks.amount : undefined;
  const unitField = asks && 'unit' in asks ? asks.unit : undefined;

  return (
    <Stack gap="md">
      <TextInput
        label="What is the goal"
        placeholder="Run a half marathon"
        value={title}
        onChange={(event) => {
          setTitle(event.currentTarget.value);
        }}
      />
      <Stack gap="xs">
        <Text kind="strong">Whose is it</Text>
        <Group gap="md">
          {people.map((person) => (
            <Checkbox
              key={person.id}
              label={person.name}
              checked={ownerIds.includes(person.id)}
              onChange={(event) => {
                setOwnerIds(
                  event.currentTarget.checked
                    ? [...ownerIds, person.id]
                    : ownerIds.filter((id) => id !== person.id),
                );
              }}
            />
          ))}
        </Group>
        <Text size="sm" tone="quiet">
          Tick nobody for a goal the whole family shares.
        </Text>
      </Stack>
      <Stack gap="xs">
        <Text kind="strong">Part of life</Text>
        <SegmentedControl
          aria-label="Part of life"
          data={[...pillars]}
          value={pillar}
          onChange={setPillar}
        />
      </Stack>
      {editing ? null : (
        <>
          <Stack gap="xs">
            <Text kind="strong">What kind of goal</Text>
            {/* Chips wrap onto a second line, so every type stays in reach as the list grows. */}
            <Chip.Group
              value={kind}
              onChange={(value) => {
                const chosen = goalTypes.find((each) => each.id === value);
                if (!chosen) return;
                setKind(chosen.id);
                setLinkId('');
              }}
            >
              <Group gap="xs" role="radiogroup" aria-label="What kind of goal">
                {goalTypes.map((each) => (
                  <Chip key={each.id} value={each.id} size="lg">
                    {each.label}
                  </Chip>
                ))}
              </Group>
            </Chip.Group>
            <Text size="sm" tone="quiet">
              {type?.hint}
            </Text>
          </Stack>
          {followable.length > 0 ? (
            <NativeSelect
              label="Where the number comes from"
              description="Follow something already on the dashboard and the goal keeps itself up."
              data={[
                { value: '', label: 'We keep it up ourselves' },
                ...followable.map((link) => ({
                  value: link.id,
                  label: `${link.name}, from ${link.place}`,
                })),
              ]}
              value={linkId}
              onChange={(event) => {
                setLinkId(event.currentTarget.value);
              }}
            />
          ) : null}
          <Group gap="md" align="flex-end">
            {amountLabel ? (
              <NumberInput
                label={amountLabel}
                min={1}
                max={999}
                allowDecimal={false}
                w="10em"
                value={amount}
                onChange={setAmount}
              />
            ) : null}
            {unitField ? (
              <TextInput
                label={unitField.label}
                placeholder={unitField.hint}
                flex={1}
                value={unit}
                onChange={(event) => {
                  setUnit(event.currentTarget.value);
                }}
              />
            ) : null}
            {asks && 'hasPer' in asks ? (
              <SegmentedControl
                aria-label="How often"
                data={[
                  { value: 'week', label: 'Every day this week' },
                  { value: 'month', label: 'Every month' },
                ]}
                value={per}
                onChange={(value) => {
                  setPer(value === 'month' ? 'month' : 'week');
                }}
              />
            ) : null}
          </Group>
        </>
      )}
      <Group gap="md" align="flex-end">
        <TextInput
          label="Due"
          placeholder="By March"
          w="14em"
          value={due}
          onChange={(event) => {
            setDue(event.currentTarget.value);
          }}
        />
        <TextInput
          label="Why it matters"
          placeholder="The spring race downtown"
          flex={1}
          value={why}
          onChange={(event) => {
            setWhy(event.currentTarget.value);
          }}
        />
      </Group>
      {editing ? (
        <Stack gap="xs">
          <Text kind="strong">How is it going</Text>
          <SegmentedControl
            aria-label="How is it going"
            data={statuses.map((each) => ({ ...each }))}
            value={status}
            onChange={(value) => {
              const chosen = statuses.find((each) => each.value === value);
              if (chosen) setStatus(chosen.value);
            }}
          />
        </Stack>
      ) : null}
      <Group justify="flex-end">
        <Button
          kind="family"
          size="lg"
          disabled={title.trim() === ''}
          onClick={() => {
            onSave({
              title: title.trim(),
              pillar,
              ownerIds,
              kind,
              amount: typeof amount === 'number' && amount > 0 ? amount : 1,
              unit: unit.trim(),
              per,
              due: due.trim(),
              why: why.trim(),
              status,
              linkId,
            });
          }}
        >
          {editing ? 'Save' : 'Add this goal'}
        </Button>
      </Group>
    </Stack>
  );
}

/**
Adds a goal or edits one. The same form for every kind: what it is, whose
it is, the part of life, then the kind and the one or two numbers that kind
needs. Leave nobody ticked for a family goal.
*/
export function GoalForm({ isOpen, onClose, editing, ...fields }: GoalFormProperties) {
  return (
    <Dialog
      opened={isOpen}
      onClose={onClose}
      title={editing ? 'Edit this goal' : 'Add a goal'}
      size="xl"
      centered
    >
      {isOpen ? <Fields {...fields} {...(editing ? { editing } : {})} /> : null}
    </Dialog>
  );
}
