import { Group, Input, Select, Stack } from '@mantine/core';
import { DateInput } from '@mantine/dates';
import { useState } from 'react';
import { pick } from '../internal/pick';
import press from '../internal/press.module.css';
import { Button } from './Button';
import { Dialog } from './Dialog';
import { NumberField } from './NumberField';
import { Panel } from './Panel';
import { Text } from './Text';
import css from './RepeatInput.module.css';
import {
  bitOf,
  customStart,
  endsOf,
  isSameRepeat,
  monthByOf,
  monthChoices,
  nameOf,
  repeatPresets,
  repeatWords,
  toggleWeekday,
  withEnds,
  withMonthBy,
  withUnit,
} from './repeat';
import type { Ends, Repeat, RepeatEvery } from './repeat';

interface RepeatInputProperties {
  label: string;
  description?: string;
  /**
  The rule, or null for once.
  */
  value: Repeat | null;
  /**
  The first day, YYYY-MM-DD: the short list and the words are read from it.
  */
  start: string;
  /**
  A chore or a to-do: a week or a month may mean any day in it.
  */
  isAnyDay: boolean;
  error?: string | undefined;
  write: (next: Repeat | null) => void;
}

const CUSTOM = 'custom';
const PICKED = 'picked';
const UNITS: readonly { every: RepeatEvery; one: string; many: string }[] = [
  { every: 'day', one: 'Day', many: 'Days' },
  { every: 'week', one: 'Week', many: 'Weeks' },
  { every: 'month', one: 'Month', many: 'Months' },
  { every: 'year', one: 'Year', many: 'Years' },
];
const ENDS: readonly { ends: Ends; label: string }[] = [
  { ends: 'never', label: 'Never' },
  { ends: 'on', label: 'On a day' },
  { ends: 'after', label: 'After' },
];
const COUNT = 10;

/**
How often, like a calendar: a short list read from the start day, and Custom for every N days,
weeks, months or years, which weekdays, which day of the month and when it ends.
*/
export function RepeatInput({
  label,
  description,
  value,
  start,
  isAnyDay,
  error,
  write,
}: RepeatInputProperties) {
  const [isCustom, setIsCustom] = useState(false);
  const presets = repeatPresets(start, isAnyDay);
  const chosen = presets.find((preset) => isSameRepeat(preset.rule, value));
  const data = [
    // A rule Custom made is first in the list, in its words.
    ...(chosen === undefined
      ? [{ value: PICKED, label: repeatWords(value, start, isAnyDay) }]
      : []),
    ...presets.map((preset) => ({ value: preset.id, label: preset.label })),
    { value: CUSTOM, label: 'Custom' },
  ];
  return (
    <>
      <Select
        label={label}
        {...(description !== undefined && { description })}
        data={data}
        value={chosen?.id ?? PICKED}
        allowDeselect={false}
        error={error}
        comboboxProps={{ withinPortal: true }}
        maxDropdownHeight={560}
        classNames={{ option: pick(css, 'option') }}
        onChange={(next) => {
          if (next === CUSTOM) {
            setIsCustom(true);
            return;
          }
          const preset = presets.find((each) => each.id === next);
          if (preset !== undefined) write(preset.rule);
        }}
      />
      {isCustom ? (
        <CustomRepeat
          value={customStart(value, start)}
          start={start}
          isAnyDay={isAnyDay}
          onClose={() => {
            setIsCustom(false);
          }}
          onSave={(next) => {
            write(next);
            setIsCustom(false);
          }}
        />
      ) : null}
    </>
  );
}

interface ChoiceProperties {
  label: string;
  isPicked: boolean;
  onPick: () => void;
}

function Choice({ label, isPicked, onPick }: ChoiceProperties) {
  return (
    <Panel
      component="button"
      type="button"
      kind={isPicked ? 'accent' : 'outlined'}
      p="xs"
      className={pick(press, 'tall')}
      role="radio"
      aria-checked={isPicked}
      onClick={onPick}
    >
      <Text kind={isPicked ? 'strong' : 'body'} ta="center" w="100%">
        {label}
      </Text>
    </Panel>
  );
}

interface CustomRepeatProperties {
  value: Repeat;
  start: string;
  isAnyDay: boolean;
  onClose: () => void;
  onSave: (next: Repeat) => void;
}

function CustomRepeat({ value, start, isAnyDay, onClose, onSave }: CustomRepeatProperties) {
  const [rule, setRule] = useState(value);
  const [ends, setEnds] = useState(endsOf(value));
  const [endsOn, setEndsOn] = useState(value.endsOn);
  const [count, setCount] = useState(value.count ?? COUNT);
  const [isTried, setIsTried] = useState(false);
  const shown = withEnds(rule, ends, endsOn, count);
  const isMissingDay = ends === 'on' && endsOn === undefined;
  const mask = rule.weekdays ?? 0;
  return (
    <Dialog opened isAbove title="Custom" onClose={onClose} size="lg" centered>
      <Stack gap="lg">
        <Group gap="sm" wrap="wrap" align="center">
          <Input.Label>Every</Input.Label>
          <NumberField
            aria-label="How many"
            w="6em"
            min={1}
            max={99}
            clampBehavior="strict"
            allowDecimal={false}
            value={rule.interval}
            onChange={(next) => {
              setRule({ ...rule, interval: typeof next === 'number' ? next : 1 });
            }}
          />
          <div className={pick(css, 'units')} role="radiogroup" aria-label="Unit">
            {UNITS.map((unit) => (
              <Choice
                key={unit.every}
                label={rule.interval === 1 ? unit.one : unit.many}
                isPicked={rule.every === unit.every}
                onPick={() => {
                  setRule(withUnit(rule, unit.every, start, isAnyDay));
                }}
              />
            ))}
          </div>
        </Group>
        {rule.every === 'week' ? (
          <Input.Wrapper label="On" {...(isAnyDay && mask === 0 && { description: 'Any day' })}>
            <div className={pick(css, 'chips')} role="group" aria-label="On">
              {[1, 2, 3, 4, 5, 6, 7].map((weekday) => {
                const isOn = (mask & bitOf(weekday)) !== 0;
                return (
                  <Panel
                    key={weekday}
                    component="button"
                    type="button"
                    kind={isOn ? 'accent' : 'outlined'}
                    className={pick(css, 'chip')}
                    role="checkbox"
                    aria-checked={isOn}
                    aria-label={nameOf(weekday)}
                    onClick={() => {
                      setRule(toggleWeekday(rule, weekday, isAnyDay));
                    }}
                  >
                    <Text kind={isOn ? 'strong' : 'body'}>{nameOf(weekday, true).charAt(0)}</Text>
                  </Panel>
                );
              })}
            </div>
          </Input.Wrapper>
        ) : null}
        {rule.every === 'month' ? (
          <Input.Wrapper label="On">
            <div className={pick(css, 'choices')} role="radiogroup" aria-label="On">
              {monthChoices(start, isAnyDay).map((choice) => (
                <Choice
                  key={choice.by}
                  label={choice.label}
                  isPicked={monthByOf(rule) === choice.by}
                  onPick={() => {
                    setRule(withMonthBy(rule, choice.by, start));
                  }}
                />
              ))}
            </div>
          </Input.Wrapper>
        ) : null}
        <Input.Wrapper label="Ends">
          <Stack gap="xs">
            <div className={pick(css, 'choices')} role="radiogroup" aria-label="Ends">
              {ENDS.map((choice) => (
                <Choice
                  key={choice.ends}
                  label={choice.label}
                  isPicked={ends === choice.ends}
                  onPick={() => {
                    setEnds(choice.ends);
                  }}
                />
              ))}
            </div>
            {ends === 'on' ? (
              <DateInput
                aria-label="Last day"
                valueFormat="ddd, MMM D, YYYY"
                placeholder="Pick a day"
                minDate={start}
                popoverProps={{ withinPortal: true }}
                value={endsOn ?? null}
                error={isTried && isMissingDay ? 'Pick the last day' : undefined}
                onChange={(next) => {
                  setEndsOn(next ?? undefined);
                }}
              />
            ) : null}
            {ends === 'after' ? (
              <Group gap="sm" wrap="nowrap">
                <NumberField
                  aria-label="Times"
                  w="7em"
                  min={2}
                  max={730}
                  clampBehavior="strict"
                  allowDecimal={false}
                  value={count}
                  onChange={(next) => {
                    setCount(typeof next === 'number' ? next : 2);
                  }}
                />
                <Text>times</Text>
              </Group>
            ) : null}
          </Stack>
        </Input.Wrapper>
        <Text kind="strong" size="lg" aria-live="polite">
          {repeatWords(shown, start, isAnyDay)}
        </Text>
        <Group justify="flex-end" gap="sm">
          <Button kind="quiet" onClick={onClose}>
            Close
          </Button>
          <Button
            onClick={() => {
              if (isMissingDay) {
                setIsTried(true);
                return;
              }
              onSave(shown);
            }}
          >
            Save
          </Button>
        </Group>
      </Stack>
    </Dialog>
  );
}
