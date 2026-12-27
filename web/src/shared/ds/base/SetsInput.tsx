import { Box, Group, Stack } from '@mantine/core';
import { IconTrash } from '@tabler/icons-react';
import { useEffect, useId, useRef, useState } from 'react';
import { touchPx } from '../theme/tokens';
import { Button } from './Button';
import { IconButton } from './IconButton';
import { Text } from './Text';
import type { setsOf } from './formRules';
import { inSetOf, problemWith, setRowsOf } from './formRules';
import type { FieldDrawer, GroupRow, SetRow } from './formFields';

interface SetsInputProperties {
  field: ReturnType<typeof setsOf>;
  row: GroupRow;
  value: unknown;
  hasProblem: boolean;
  write: (next: readonly SetRow[]) => void;
  /**
  Draws each field of a set: the form's own, handed in so this file need not import the form.
  */
  Field: FieldDrawer;
}

/**
A row's nested list: a quiet button while it is closed, then a row for each set: its number, a column
for each field (named once above the rows) and a remove, at every width, an add after the last and a button that closes
it and clears the sets. A new set starts blank with the cursor in its first field.
*/
export function SetsInput({ field, row, value, hasProblem, write, Field }: SetsInputProperties) {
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
              <Field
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
