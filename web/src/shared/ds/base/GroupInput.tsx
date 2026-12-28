import { Box, Group, Stack, SimpleGrid } from '@mantine/core';
import { IconTrash } from '@tabler/icons-react';
import { useId, useState } from 'react';
import { formRowWide, touchPx } from '../theme/tokens';
import { pick } from '../internal/pick';
import groupFields from './GroupFields.module.css';
import { Button } from './Button';
import { IconButton } from './IconButton';
import { Panel } from './Panel';
import { Text } from './Text';
import { rowTitle, useRowFocus } from './useRowFocus';
import { askedOf, fieldsOf, numbersOf, problemWith, rowsOf } from './formRules';
import type { FieldDrawer, FormField, GroupRow, GroupSpec } from './formFields';

interface GroupInputProperties {
  field: GroupSpec;
  value: unknown;
  /**
  The person has tried to send and a row is wrong: say what is wrong under its fields.
  */
  hasProblem: boolean;
  write: (next: readonly GroupRow[]) => void;
  /**
  Draws each field of a row: the form's own, handed in so this file need not import the form.
  */
  Field: FieldDrawer;
}

/**
A repeated group: a heading, one row of fields for each entry, a remove on every
row and an add after the last. A new row starts blank with the cursor in its
first field; after a remove the cursor goes to the row that took its place, or
to the add button when the last row went.
*/
export function GroupInput({ field, value, hasProblem, write, Field }: GroupInputProperties) {
  const rows = rowsOf(value);
  const noteId = useId();
  // A row is not its place in the list: each keeps an id, so a row below a removed
  // one stays the same input, with what was typed in it and the cursor. They are
  // kept here, in step with add and remove, never on the value.
  const [held, setHeld] = useState(() => ({ ids: rows.map((_row, at) => at), next: rows.length }));
  const ids = held.ids.length === rows.length ? held.ids : rows.map((_row, at) => -1 - at);
  // Where the cursor goes after the next draw: a row, or the add button.
  const { box, focus } = useRowFocus('data-row-id', 'data-group-add');
  const name = rowTitle(field.rowName);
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
          <Field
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
              focus(taken ?? 'add');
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
                        <Field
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
                    <Field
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
            focus(held.next);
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
