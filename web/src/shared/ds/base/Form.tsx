import {
  Autocomplete,
  Box,
  ColorInput,
  ColorSwatch,
  Flex,
  Group,
  Input,
  NativeSelect,
  PasswordInput,
  Select,
  Stack,
  Switch,
  Textarea,
  TextInput,
  SimpleGrid,
  UnstyledButton,
} from '@mantine/core';
import type { DataAttributes } from '@mantine/core';
import { DateInput, TimePicker } from '@mantine/dates';
import { IconCheck, IconTrash } from '@tabler/icons-react';
import { useEffect, useId, useRef, useState } from 'react';
import type { ComponentProps, ReactNode, SyntheticEvent } from 'react';
import { holdUnsaved } from '@/lib/unsaved';
import { formRowWide, personColours, surfaces, touchPx } from '../theme/tokens';
import { PeoplePicker } from '../people/PeoplePicker';
import { pick } from '../internal/pick';
import groupFields from './GroupFields.module.css';
import classes from './Swatch.module.css';
import { Icon } from './Icon';
import { Button } from './Button';
import { IconButton } from './IconButton';
import { NumberField } from './NumberField';
import { FailCallout } from './FailCallout';
import { Panel } from './Panel';
import { useIsInDialog } from './inDialog';
import { Text } from './Text';
import type { FormField, GroupRow, GroupSpec, SetRow } from './formFields';
export type { FormField } from './formFields';
import {
  askedOf,
  fieldsOf,
  inSetOf,
  isNeeded,
  numbersOf,
  problemWith,
  rowsOf,
  setRowsOf,
  setsOf,
  settledName,
  settledOf,
  specOf,
} from './formRules';
import { DurationInput } from './DurationInput';
import { AmountInput } from './AmountInput';
import { ChoicesInput } from './ChoicesInput';

// What each arrow key does in a radio group: back or forward one.
const ARROWS: Record<string, number | undefined> = {
  ArrowLeft: -1,
  ArrowUp: -1,
  ArrowRight: 1,
  ArrowDown: 1,
};

// A swatch is a touch-sized target; the circle leaves room around it for its ring.
const SWATCH_GAP = 8;

interface SetsInputProperties {
  field: ReturnType<typeof setsOf>;
  row: GroupRow;
  value: unknown;
  hasProblem: boolean;
  write: (next: readonly SetRow[]) => void;
}

/**
A row's nested list: a quiet button while it is closed, then a row for each set: its number, a column
for each field (named once above the rows) and a remove, at every width, an add after the last and a button that closes
it and clears the sets. A new set starts blank with the cursor in its first field.
*/
function SetsInput({ field, row, value, hasProblem, write }: SetsInputProperties) {
  const sets = setRowsOf(value);
  const [isOpen, setOpen] = useState(sets.length > 0);
  const noteId = useId();
  const box = useRef<HTMLDivElement>(null);
  const [goTo, setGoTo] = useState<{ target: number | 'add' }>();
  useEffect(() => {
    if (!goTo) return;
    const where =
      goTo.target === 'add'
        ? '[data-sets-add]'
        : `[data-set-at="${String(goTo.target)}"] :is(input, select, textarea)`;
    box.current?.querySelector<HTMLElement>(where)?.focus();
  }, [goTo]);
  // What starts() last gave: sets still equal to it are untouched, and follow the row when it
  // changes (Sets, Reps or Weight); a set the person has edited is left alone.
  const given = useRef<string | undefined>(undefined);
  const wanted = JSON.stringify(field.starts?.(row).slice(0, field.max) ?? []);
  const held = JSON.stringify(sets);
  useEffect(() => {
    if (!isOpen || field.starts === undefined) return;
    // Sets that were not what starts() gives when first seen (saved and edited) count as edited.
    given.current ??= held === wanted ? held : 'edited';
    const isUntouched = given.current === held;
    if (isUntouched && held !== wanted) {
      given.current = wanted;
      write(JSON.parse(wanted) as SetRow[]);
    } else if (!isUntouched && held === wanted) {
      given.current = held;
    }
  }, [isOpen, field, wanted, held, write]);
  const name = field.rowName.charAt(0).toUpperCase() + field.rowName.slice(1);
  if (!isOpen) {
    return (
      <Button
        kind="quiet"
        h={touchPx}
        onClick={() => {
          write(field.starts?.(row).slice(0, field.max) ?? []);
          setOpen(true);
        }}
      >
        {field.label}
      </Button>
    );
  }
  const isAtMost = sets.length >= field.max;
  // One row at every width: the number, one column for each field (its name said once, above), the bin.
  const columns = field.fields.filter((each) =>
    sets.some((set) => each.isShown?.(set, row) ?? true),
  );
  const rowStyle = {
    display: 'grid',
    alignItems: 'center',
    gap: 'var(--mantine-spacing-xs)',
    gridTemplateColumns: `var(--mantine-spacing-lg) repeat(${String(columns.length)}, minmax(0, 1fr)) ${String(touchPx)}px`,
  };
  return (
    <Stack ref={box} gap="xs" role="group" aria-label={field.label}>
      <Box aria-hidden style={{ ...rowStyle, alignItems: 'end' }}>
        <span />
        {columns.map((each) => (
          <Text key={each.key} size="xs" kind="strong" tone="quiet">
            {each.kind === 'amount' && each.unit !== undefined
              ? `${each.label} (${each.unit})`
              : each.label}
          </Text>
        ))}
        <span />
      </Box>
      {sets.map((set, index) => (
        // A set has no id of its own: its place in the list is its key.
        <Box
          key={index}
          data-set-at={index}
          role="group"
          aria-label={`${name} ${String(index + 1)}`}
          style={rowStyle}
        >
          <Text kind="strong">{index + 1}</Text>
          {columns.map((each) =>
            (each.isShown?.(set, row) ?? true) ? (
              <FieldInput
                key={each.key}
                field={inSetOf(each)}
                draft={set}
                ariaLabel={`${name} ${String(index + 1)} ${each.label.toLowerCase()}`}
                error={hasProblem ? problemWith(inSetOf(each), set[each.key], set) : undefined}
                onChange={(next) => {
                  write(sets.map((existing, at) => (at === index ? next : existing)));
                }}
              />
            ) : (
              <span key={each.key} />
            ),
          )}
          <IconButton
            kind="soft-danger"
            isTouchSized
            label={`Remove ${field.rowName} ${String(index + 1)}`}
            icon={IconTrash}
            onClick={() => {
              setGoTo({ target: sets.length > index + 1 ? index : 'add' });
              write(sets.filter((_set, at) => at !== index));
            }}
          />
        </Box>
      ))}
      <Group gap="sm">
        <Button
          kind="quiet"
          h={touchPx}
          data-sets-add
          disabled={isAtMost}
          {...(isAtMost && { 'aria-describedby': noteId })}
          onClick={() => {
            setGoTo({ target: sets.length });
            write([...sets, { ...field.blank }]);
          }}
        >
          {field.addLabel}
        </Button>
        <Button
          kind="quiet"
          h={touchPx}
          onClick={() => {
            write([]);
            setOpen(false);
          }}
        >
          {field.closeLabel}
        </Button>
        {isAtMost ? (
          <Text id={noteId} size="sm" tone="quiet">
            {field.maxNote}
          </Text>
        ) : null}
      </Group>
    </Stack>
  );
}

interface GroupInputProperties {
  field: GroupSpec;
  value: unknown;
  /**
  The person has tried to send and a row is wrong: say what is wrong under its fields.
  */
  hasProblem: boolean;
  write: (next: readonly GroupRow[]) => void;
}

/**
A repeated group: a heading, one row of fields for each entry, a remove on every
row and an add after the last. A new row starts blank with the cursor in its
first field; after a remove the cursor goes to the row that took its place, or
to the add button when the last row went.
*/
function GroupInput({ field, value, hasProblem, write }: GroupInputProperties) {
  const rows = rowsOf(value);
  const noteId = useId();
  const box = useRef<HTMLDivElement>(null);
  // A row is not its place in the list: each keeps an id, so a row below a removed
  // one stays the same input, with what was typed in it and the cursor. They are
  // kept here, in step with add and remove, never on the value.
  const [held, setHeld] = useState(() => ({ ids: rows.map((_row, at) => at), next: rows.length }));
  const ids = held.ids.length === rows.length ? held.ids : rows.map((_row, at) => -1 - at);
  // Where the cursor goes after the next draw: a row by id, or the add button.
  const [goTo, setGoTo] = useState<{ target: number | 'add' }>();
  useEffect(() => {
    if (!goTo) return;
    const where =
      goTo.target === 'add'
        ? '[data-group-add]'
        : `[data-row-id="${String(goTo.target)}"] :is(input, select, textarea)`;
    box.current?.querySelector<HTMLElement>(where)?.focus();
  }, [goTo]);
  const name = field.rowName.charAt(0).toUpperCase() + field.rowName.slice(1);
  const isAtMost = rows.length >= field.max;
  return (
    <Stack ref={box} gap="sm" role="group" aria-label={field.label}>
      <Stack gap={0}>
        <Text kind="strong">{field.label}</Text>
        {field.description ? (
          <Text size="sm" tone="quiet">
            {field.description}
          </Text>
        ) : null}
      </Stack>
      {rows.map((row, index) => {
        const fieldOf = (each: FormField<GroupRow>) => (
          <FieldInput
            field={each}
            draft={row}
            error={
              hasProblem && problemWith(each, row[each.key], row) !== undefined
                ? problemWith(each, row[each.key], row)
                : undefined
            }
            onChange={(next) => {
              write(rows.map((existing, at) => (at === index ? next : existing)));
            }}
          />
        );
        const remove = (
          <IconButton
            kind="soft-danger"
            isTouchSized
            label={`Remove ${field.rowName} ${String(index + 1)}`}
            icon={IconTrash}
            onClick={() => {
              const taken = ids[index + 1];
              setHeld({ ids: ids.filter((_id, at) => at !== index), next: held.next });
              setGoTo({ target: taken ?? 'add' });
              write(rows.filter((_row, at) => at !== index));
            }}
          />
        );
        const hasNumbers = numbersOf(field, row) >= 2;
        return (
          <Panel key={ids[index]} kind="outlined" radius="sm" px="sm" py="sm">
            <Group
              data-row-id={ids[index]}
              role="group"
              aria-label={`${name} ${String(index + 1)}`}
              {...(field.note?.(row) !== undefined && {
                'aria-describedby': `${noteId}-note-${String(ids[index])}`,
              })}
              wrap="nowrap"
              align="flex-end"
              gap="sm"
            >
              <Stack gap="sm" flex={1} miw={0}>
                {hasNumbers ? (
                  <Box className={pick(groupFields, 'room')}>
                    <Box
                      className={pick(groupFields, 'fields')}
                      style={{ '--fields-numbers': String(numbersOf(field, row)) }}
                    >
                      {fieldsOf(field, row)
                        .filter((each) => each.kind !== 'amount')
                        .map((each, at) => (
                          <Box key={each.key} miw={0} mod={{ wide: true, head: at === 0 }}>
                            {fieldOf(each)}
                          </Box>
                        ))}
                      <Box className={pick(groupFields, 'numbers')}>
                        {fieldsOf(field, row)
                          .filter((each) => each.kind === 'amount')
                          .map((each) => (
                            <Box key={each.key} miw={0}>
                              {fieldOf(each)}
                            </Box>
                          ))}
                      </Box>
                      <Box className={pick(groupFields, 'bin')}>{remove}</Box>
                    </Box>
                  </Box>
                ) : (
                  <SimpleGrid
                    // By the row's own width, not the screen's: a row in a narrow column stays readable.
                    type="container"
                    cols={{
                      base: 1,
                      [formRowWide.two]: 2,
                      [formRowWide.all]: Math.min(
                        4,
                        Math.max(
                          1,
                          askedOf(field, row).filter((each) => each.kind !== 'sets').length,
                        ),
                      ),
                    }}
                    spacing="md"
                    miw={0}
                  >
                    {askedOf(field, row)
                      .filter((each) => each.kind !== 'sets')
                      .map((each) => (
                        <FieldInput
                          key={each.key}
                          field={each}
                          draft={row}
                          error={
                            hasProblem && problemWith(each, row[each.key], row) !== undefined
                              ? problemWith(each, row[each.key], row)
                              : undefined
                          }
                          onChange={(next) => {
                            write(rows.map((existing, at) => (at === index ? next : existing)));
                          }}
                        />
                      ))}
                  </SimpleGrid>
                )}
                {askedOf(field, row)
                  .filter((each) => each.kind === 'sets')
                  .map((each) => (
                    <FieldInput
                      key={each.key}
                      field={each}
                      draft={row}
                      error={
                        hasProblem && problemWith(each, row[each.key], row) !== undefined
                          ? problemWith(each, row[each.key], row)
                          : undefined
                      }
                      onChange={(next) => {
                        write(rows.map((existing, at) => (at === index ? next : existing)));
                      }}
                    />
                  ))}
                {field.note?.(row) === undefined ? null : (
                  <Text id={`${noteId}-note-${String(ids[index])}`} size="sm" tone="quiet">
                    {field.note(row)}
                  </Text>
                )}
              </Stack>
              {hasNumbers ? null : remove}
            </Group>
          </Panel>
        );
      })}
      <Group gap="sm">
        <Button
          kind="quiet"
          h={touchPx}
          data-group-add
          disabled={isAtMost}
          {...(isAtMost && { 'aria-describedby': noteId })}
          onClick={() => {
            setHeld({ ids: [...ids, held.next], next: held.next + 1 });
            setGoTo({ target: held.next });
            write([...rows, { ...field.blank }]);
          }}
        >
          {field.addLabel}
        </Button>
        {isAtMost ? (
          <Text id={noteId} size="sm" tone="quiet">
            {field.maxNote}
          </Text>
        ) : null}
      </Group>
    </Stack>
  );
}

interface FieldInputProperties<Values> {
  field: FormField<Values>;
  draft: Values;
  /**
  Names a field by itself, with no label drawn, no stepper arrows on a number and its unit left
  to the column head: for a row whose columns are headed once, above it.
  */
  ariaLabel?: string;
  error: string | undefined;
  onChange: (next: Values) => void;
}

function FieldInput<Values>({
  field,
  draft,
  ariaLabel,
  error,
  onChange,
}: FieldInputProperties<Values>) {
  const value: unknown = (draft as Record<string, unknown>)[field.key];
  const words = typeof value === 'string' ? value : '';
  const write = (
    next:
      | string
      | number
      | boolean
      | readonly number[]
      | readonly string[]
      | readonly GroupRow[]
      | readonly SetRow[],
  ) => {
    onChange({ ...draft, [field.key]: next });
  };
  switch (field.kind) {
    case 'text': {
      return (
        <TextInput
          {...(ariaLabel === undefined
            ? { label: field.label, description: field.description }
            : { 'aria-label': ariaLabel })}
          required={field.isRequired === true}
          disabled={field.isDisabled === true}
          value={words}
          error={error}
          {...(field.maxLength !== undefined && { maxLength: field.maxLength })}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'textarea': {
      return (
        <Textarea
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          autosize
          minRows={field.rows ?? 2}
          disabled={field.isDisabled === true}
          {...(field.placeholder !== undefined && { placeholder: field.placeholder })}
          {...(field.maxLength !== undefined && { maxLength: field.maxLength })}
          value={words}
          error={error}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'secret': {
      if (field.isKey) {
        return (
          <TextInput
            type="password"
            label={field.label}
            description={field.description}
            required={field.isRequired === true}
            disabled={field.isDisabled === true}
            autoComplete="off"
            spellCheck={false}
            {...(field.maxLength !== undefined && { maxLength: field.maxLength })}
            // Keeps a password manager from offering to save a key as a password.
            data-1p-ignore
            data-lpignore="true"
            data-bwignore
            data-form-type="other"
            value={words}
            error={error}
            onChange={(event) => {
              write(event.currentTarget.value);
            }}
          />
        );
      }
      return (
        <PasswordInput
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          inputMode="numeric"
          autoComplete="off"
          value={words}
          error={error}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'color': {
      const listed = typeof field.swatches === 'function' ? field.swatches(draft) : field.swatches;
      const offered = listed?.map((swatch) =>
        typeof swatch === 'string'
          ? {
              value: swatch,
              name: personColours.find((colour) => colour.value === swatch)?.name ?? 'Color',
            }
          : swatch,
      );
      const takenBy = new Map(
        (typeof field.taken === 'function' ? field.taken(draft) : (field.taken ?? [])).map(
          (one) => [one.color, one.name],
        ),
      );
      // A fixed set of colors is a row of round swatches to tap, never a code.
      if (offered) {
        return (
          <Input.Wrapper
            label={field.label}
            description={field.description}
            required={field.isRequired === true}
            error={error}
          >
            <Group
              gap={0}
              mt="xs"
              role="radiogroup"
              aria-label={field.label}
              onKeyDown={(event) => {
                const step = ARROWS[event.key];
                if (step === undefined || offered.length === 0) return;
                event.preventDefault();
                // With nothing picked, the first arrow goes to the first or the last swatch.
                const at = offered.findIndex((swatch) => swatch.value === words);
                const first = step > 0 ? 0 : offered.length - 1;
                const start = at === -1 ? first : (at + step + offered.length) % offered.length;
                // A taken color is passed over: the first free one from there, in the arrow's way.
                const next = offered
                  .map(
                    (_, away) =>
                      (start + step * away + offered.length * offered.length) % offered.length,
                  )
                  .find((index) => !takenBy.has(offered[index]?.value ?? ''));
                if (next === undefined) return;
                const hex = offered[next]?.value;
                if (hex === undefined || takenBy.has(hex)) return;
                write(hex);
                event.currentTarget.querySelectorAll<HTMLElement>('[role="radio"]')[next]?.focus();
              }}
            >
              {offered.map(({ value: hex, name }, index) => {
                const isPicked = hex === words;
                const owner = takenBy.get(hex);
                const isTaken = owner !== undefined && !isPicked;
                // One tab stop: the picked swatch, or the first free one when none is.
                const firstFree = offered.findIndex((swatch) => !takenBy.has(swatch.value));
                const isStop =
                  isPicked ||
                  (index === firstFree && offered.every((swatch) => swatch.value !== words));
                return (
                  <UnstyledButton
                    key={hex}
                    type="button"
                    role="radio"
                    aria-checked={isPicked}
                    aria-disabled={isTaken || undefined}
                    data-taken={isTaken || undefined}
                    tabIndex={isStop ? 0 : -1}
                    aria-label={isTaken ? `${name}, taken by ${owner}` : name}
                    className={classes['pick']}
                    style={{ width: touchPx, height: touchPx }}
                    onClick={() => {
                      if (!isTaken) write(hex);
                    }}
                  >
                    <ColorSwatch
                      color={hex}
                      size={touchPx - SWATCH_GAP}
                      className={classes['dot']}
                    />
                    {isTaken ? (
                      <span
                        aria-hidden="true"
                        className={classes['owner']}
                        style={{ color: surfaces.light.text }}
                      >
                        {owner.slice(0, 1).toUpperCase()}
                      </span>
                    ) : null}
                  </UnstyledButton>
                );
              })}
            </Group>
          </Input.Wrapper>
        );
      }
      return (
        <ColorInput
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          format="hex"
          value={words}
          error={error}
          onChange={write}
        />
      );
    }
    case 'date': {
      return (
        <DateInput
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          valueFormat="ddd, MMM D, YYYY"
          clearable={field.isRequired !== true}
          clearButtonProps={{ 'aria-label': 'Clear the day' }}
          popoverProps={{ withinPortal: true }}
          value={words === '' ? null : words}
          error={error}
          onChange={(next) => {
            write(next ?? '');
          }}
        />
      );
    }
    case 'time': {
      return (
        <TimePicker
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          clearable={field.isRequired !== true}
          clearButtonProps={{ 'aria-label': 'Clear the time' }}
          withDropdown
          // The household reads the clock as 9:00 AM, with no leading zero; the value stays 24 hour.
          format="12h"
          hoursInputProps={hourBox(words)}
          value={words}
          error={error}
          onChange={write}
        />
      );
    }
    case 'select': {
      const offered = typeof field.options === 'function' ? field.options(draft) : field.options;
      if (field.isBig === true && field.isOpenEnded !== true) {
        const things = offered.map((one) =>
          typeof one === 'string' ? { value: one, label: one } : one,
        );
        return (
          <Input.Wrapper label={field.label} description={field.description} error={error}>
            <Box
              mt="xs"
              className={classes['bigRow']}
              role="radiogroup"
              aria-label={field.label}
              aria-disabled={field.isDisabled === true || undefined}
              onKeyDown={(event) => {
                const step = ARROWS[event.key];
                if (step === undefined || things.length === 0 || field.isDisabled === true) return;
                event.preventDefault();
                // With nothing picked, the first arrow goes to the first or the last choice.
                const at = things.findIndex((one) => one.value === words);
                const first = step > 0 ? 0 : things.length - 1;
                const next = at === -1 ? first : (at + step + things.length) % things.length;
                const value = things[next]?.value;
                if (value === undefined) return;
                write(value);
                event.currentTarget.querySelectorAll<HTMLElement>('[role="radio"]')[next]?.focus();
              }}
            >
              {things.map((one, index) => {
                const isPicked = one.value === words;
                // One tab stop: the picked choice, or the first when none is.
                const isStop =
                  isPicked || (index === 0 && things.every((other) => other.value !== words));
                return (
                  <Panel
                    key={one.value}
                    component="button"
                    type="button"
                    role="radio"
                    aria-checked={isPicked}
                    disabled={field.isDisabled === true}
                    tabIndex={isStop ? 0 : -1}
                    kind={isPicked ? 'accent' : 'outlined'}
                    p="sm"
                    className={classes['big']}
                    onClick={() => {
                      write(one.value);
                    }}
                  >
                    <Group gap="sm" wrap="nowrap" justify="center">
                      {one.icon ? (
                        <Icon of={one.icon} size="lg" tone={isPicked ? 'active' : 'inherit'} />
                      ) : null}
                      <Text kind={isPicked ? 'strong' : 'body'}>{one.label}</Text>
                      {isPicked ? <Icon of={IconCheck} /> : null}
                    </Group>
                  </Panel>
                );
              })}
            </Box>
          </Input.Wrapper>
        );
      }
      if (field.isOpenEnded) {
        const names = typeof field.options === 'function' ? field.options(draft) : field.options;
        return (
          <Autocomplete
            {...(ariaLabel === undefined
              ? { label: field.label, ...(field.description && { description: field.description }) }
              : { 'aria-label': ariaLabel })}
            disabled={field.isDisabled === true}
            data={names}
            value={words}
            error={error}
            {...(field.maxLength !== undefined && { maxLength: field.maxLength })}
            onChange={write}
            // Left, a typed name is trimmed and, matching an option but for its case, becomes it.
            onBlur={() => {
              write(settledName(words, names));
            }}
          />
        );
      }
      if (field.isSearchable) {
        return (
          <Select
            {...(ariaLabel === undefined
              ? { label: field.label, ...(field.description && { description: field.description }) }
              : { 'aria-label': ariaLabel })}
            disabled={field.isDisabled === true}
            data={[...offered]}
            value={words === '' ? null : words}
            error={error}
            searchable
            allowDeselect={false}
            onChange={(next) => {
              if (next !== null) write(next);
            }}
          />
        );
      }
      return (
        <NativeSelect
          {...(ariaLabel === undefined
            ? { label: field.label, ...(field.description && { description: field.description }) }
            : { 'aria-label': ariaLabel })}
          disabled={field.isDisabled === true}
          data={[...(typeof field.options === 'function' ? field.options(draft) : field.options)]}
          value={words}
          error={error}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'number': {
      return (
        <NumberField
          label={field.label}
          required
          allowDecimal={false}
          min={field.min}
          max={field.max}
          // Out of range is said under the field when the form is sent, not
          // quietly changed to the nearest bound when the field is left.
          clampBehavior="none"
          value={typeof value === 'number' && !Number.isNaN(value) ? value : ''}
          error={error}
          onChange={(next) => {
            write(typeof next === 'number' ? next : NaN);
          }}
        />
      );
    }
    case 'amount': {
      return (
        <AmountInput
          field={field}
          words={words}
          error={error}
          write={write}
          {...(ariaLabel !== undefined && { ariaLabel })}
        />
      );
    }
    case 'figure': {
      const text = field.value(draft);
      if (text === undefined) return null;
      // No label: the words say it all on one line ("Counts from next week").
      if (field.label === '') return <Text kind="strong">{text}</Text>;
      return (
        <Stack gap={0}>
          <Text size="sm" tone="quiet">
            {field.label}
          </Text>
          <Text kind="strong">{text}</Text>
        </Stack>
      );
    }
    case 'duration': {
      return (
        <DurationInput
          field={field}
          words={words}
          error={error}
          write={write}
          {...(ariaLabel !== undefined && { ariaLabel })}
        />
      );
    }
    case 'sets': {
      return (
        <SetsInput
          field={setsOf(field)}
          row={draft as unknown as GroupRow}
          value={value}
          hasProblem={error !== undefined}
          write={write}
        />
      );
    }
    case 'people': {
      const picked = Array.isArray(value)
        ? value.filter((each): each is number => typeof each === 'number')
        : [];
      return (
        <Input.Wrapper
          label={field.label}
          description={field.description}
          error={error}
          required={isNeeded(field, draft)}
        >
          <Box mt="xs">
            <PeoplePicker
              label={field.label}
              people={field.people}
              picked={picked}
              onChange={(next) => {
                const other = field.takesFrom;
                const there: unknown = other === undefined ? undefined : draft[other];
                const added = next.filter((id) => !picked.includes(id));
                if (other === undefined || added.length === 0 || !Array.isArray(there)) {
                  write(next);
                  return;
                }
                const kept: unknown[] = there;
                onChange({
                  ...draft,
                  [field.key]: next,
                  [other]: kept.filter((id) => typeof id !== 'number' || !added.includes(id)),
                });
              }}
            />
          </Box>
        </Input.Wrapper>
      );
    }
    case 'choices': {
      return <ChoicesInput field={field} value={value} error={error} write={write} />;
    }
    case 'group': {
      return (
        <GroupInput
          field={specOf(field)}
          value={value}
          hasProblem={error !== undefined}
          write={write}
        />
      );
    }
    case 'switch': {
      return (
        <Switch
          label={field.label}
          description={field.description}
          checked={value === true}
          onChange={(event) => {
            write(event.currentTarget.checked);
          }}
        />
      );
    }
  }
}

/**
The hour box as the household reads it: "9", not "09", and only as wide as
the hour, so "9:00 PM" has no gap before the colon. Mantine's box takes how
to write its number, though its props are typed as an input's.
*/
function hourBox(time: string): ComponentProps<'input'> &
  DataAttributes & {
    padValue: (hour: number) => string;
  } {
  const hour = Number(time.slice(0, 2));
  const digits = time === '' ? 2 : String(((hour + 11) % 12) + 1).length;
  return { padValue: String, style: { width: `calc(${String(digits)}ch + 0.3em)` } };
}

function isPaired<Values>(field: FormField<Values>): boolean {
  return (field.kind === 'date' || field.kind === 'time') && field.isPaired === true;
}

interface FormProperties<Values> {
  /**
  What to ask, in order. A form is described, not laid out: every form on
  the wall and in Admin then checks and words its mistakes the same way.
  */
  fields: readonly FormField<Values>[];
  /**
  What is typed so far. The form holds nothing: the screen that opened it
  owns the draft, so it decides what a new one starts with.
  */
  value: Values;
  onChange: (next: Values) => void;
  /**
  Called with the draft once every field is right. A wrong field shows its
  problem instead, and only after the first try, so nobody is told off for
  a form they have not finished. A second submit while the first is being
  sent is ignored: return the request's promise to hold it until it settles,
  or set `isBusy`.
  */
  onSubmit: (value: Values) => unknown;
  /**
  The words on the button that submits. "Save" when left out.
  */
  submitLabel?: string;
  /**
  Shows Cancel beside the button: a form in a dialog.
  */
  onCancel?: () => void;
  /**
  Why the last submit did not happen, in the server's words.
  */
  error?: string | undefined;
  /**
  The submit is on its way: the button waits, and Cancel waits with it.
  */
  isBusy?: boolean;
  /**
  What the server refused about one field, shown on that field.
  */
  fieldErrors?: Partial<Record<string, string>>;
  /**
  The form cannot be sent now, and its submit button says so.
  */
  isDisabled?: boolean;
  /**
  Something at the start of the foot, apart from Cancel and the submit: a
  Delete beside them.
  */
  footStart?: ReactNode;
  /**
  Anything between the fields and the buttons that is not a field.
  */
  children?: ReactNode;
  /**
  Something kept above the fields in a dialog while they scroll: a preview
  of what the fields change.
  */
  pinned?: ReactNode;
  /**
  The form's id, so a button elsewhere can submit it with `form="..."`.
  */
  formId?: string;
  /**
  The submit is not drawn: a `FlowBar` fixed at the foot of the screen submits this form by its `formId`.
  Cancel and `footStart` go with it. Not for a form in a dialog.
  */
  isSubmittedFromBar?: boolean;
}

/**
A form built from a list of fields. It draws each input, checks what was
typed when the person submits, says what is wrong under the field, and
hands back a draft that is right.

    <Form fields={fields} value={draft} onChange={setDraft} onSubmit={save} />

Use it for any add or edit; `CrudAdmin` is this in a dialog over a table.
A new kind of input is a new `kind` here (see the README), never a Mantine
input styled by hand in a module.
*/
export function Form<Values>({
  fields,
  value,
  onChange,
  onSubmit,
  submitLabel = 'Save',
  onCancel,
  error,
  isBusy = false,
  isDisabled = false,
  fieldErrors,
  footStart,
  children,
  pinned,
  formId,
  isSubmittedFromBar = false,
}: FormProperties<Values>) {
  const [hasTried, setHasTried] = useState(false);
  // Typed into and not yet sent: the wall waits before it forgets who is here.
  const [isEdited, setIsEdited] = useState(false);
  useEffect(() => (isEdited ? holdUnsaved() : undefined), [isEdited]);
  const edit = (next: Values) => {
    setIsEdited(true);
    onChange(next);
  };
  const isInDialog = useIsInDialog();
  const asked = fields.filter((field) => field.isShown?.(value) ?? true);
  const problems = asked.map((field) =>
    problemWith(field, (value as Record<string, unknown>)[field.key], value),
  );
  // Which fields are drawn beside the one before: a paired field opens a pair
  // unless it is itself the second of one.
  const seconds = new Set<number>();
  for (const [index, field] of asked.entries()) {
    if (!seconds.has(index) && isPaired(field) && index + 1 < asked.length) seconds.add(index + 1);
  }
  // Set at once, not on the next draw, so two submits in the same breath send once.
  const inFlight = useRef(false);
  const send = async (event: SyntheticEvent) => {
    event.preventDefault();
    if (isBusy || isDisabled || inFlight.current) return;
    if (problems.some((problem) => problem !== undefined)) {
      setHasTried(true);
      return;
    }
    inFlight.current = true;
    try {
      await onSubmit(settledOf(fields, value));
      setIsEdited(false);
    } catch {
      // The caller shows its own refusal; the form only lets go.
    } finally {
      inFlight.current = false;
    }
  };
  const submit = (event: SyntheticEvent) => {
    void send(event);
  };
  // From 576 wide, one row: the destructive button at the start, Cancel, then the main action. On
  // a phone the main action takes a full row at the bottom, and the rest sit together above it.
  const foot = (
    <Flex
      direction={{ base: 'column', xs: 'row' }}
      justify="flex-end"
      align={{ base: 'stretch', xs: 'center' }}
      gap="sm"
      pt="md"
      {...(isInDialog && { style: { flex: 'none' } })}
    >
      {footStart || onCancel ? (
        <Group justify={footStart ? 'space-between' : 'flex-end'} gap="sm" wrap="nowrap" flex={1}>
          {footStart ? <div>{footStart}</div> : null}
          {onCancel ? (
            <Button
              kind="quiet"
              disabled={isBusy}
              onClick={onCancel}
              {...(isInDialog && { h: 44 })}
            >
              Cancel
            </Button>
          ) : null}
        </Group>
      ) : null}
      <Button
        type="submit"
        disabled={isBusy || isDisabled}
        w={{ base: '100%', xs: 'auto' }}
        {...(isInDialog && { h: 44 })}
      >
        {submitLabel}
      </Button>
    </Flex>
  );
  const refusal = error ? <FailCallout error={error} /> : null;
  const body = (
    <Stack gap="md">
      {asked.map((field, index) => {
        // The second of a pair is drawn beside the first, by the first.
        if (seconds.has(index)) return null;
        const next = asked[index + 1];
        const first = (
          <FieldInput
            key={field.key}
            field={field}
            draft={value}
            error={fieldErrors?.[field.key] ?? (hasTried ? problems[index] : undefined)}
            onChange={edit}
          />
        );
        return next && isPaired(field) ? (
          <SimpleGrid key={field.key} cols={{ base: 1, xs: 2 }} spacing="md">
            {first}
            <FieldInput
              key={next.key}
              field={next}
              draft={value}
              error={fieldErrors?.[next.key] ?? (hasTried ? problems[index + 1] : undefined)}
              onChange={edit}
            />
          </SimpleGrid>
        ) : (
          first
        );
      })}
      {children}
      {isInDialog ? null : refusal}
    </Stack>
  );
  // In a dialog the fields scroll and the foot stays below them, never over them.
  return isInDialog ? (
    <form
      noValidate
      onSubmit={submit}
      style={{ flex: 1, minHeight: 0, display: 'flex', flexDirection: 'column' }}
    >
      {pinned ? <div style={{ flex: 'none', paddingBottom: 12 }}>{pinned}</div> : null}
      <div style={{ flex: 1, minHeight: 0, overflowY: 'auto', padding: 4, margin: -4 }}>{body}</div>
      {/* Beside the pinned buttons, so a refusal is in view however far the form is scrolled. */}
      {refusal ? <div style={{ flex: 'none', paddingTop: 12 }}>{refusal}</div> : null}
      {foot}
    </form>
  ) : (
    <form noValidate onSubmit={submit} {...(formId !== undefined && { id: formId })}>
      <Stack gap="md">
        {body}
        {isSubmittedFromBar ? null : foot}
      </Stack>
    </form>
  );
}
