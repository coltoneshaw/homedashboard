import { Checkbox, Group, NativeSelect, TextInput } from '@mantine/core';
import { Button } from './Button';

interface Option {
  value: string;
  label: string;
}

interface SearchFilter {
  kind: 'search';
  key: string;
  label: string;
  placeholder?: string;
}

interface PickFilter {
  kind: 'pick';
  key: string;
  label: string;
  /**
  What the choice that does not narrow is called: "Every module".
  */
  any: string;
  options: readonly Option[];
}

interface ChecksFilter {
  kind: 'checks';
  key: string;
  label: string;
  options: readonly Option[];
}

/**
One thing a list can be narrowed by: words to find, one of a few choices,
or any of a few choices ticked.
*/
export type FilterField = SearchFilter | PickFilter | ChecksFilter;

/**
What a list is narrowed to, by each field's key. A search or a pick is a
string, '' when it does not narrow; checks are the values ticked.
*/
export type FilterValues = Readonly<Record<string, string | readonly string[]>>;

interface FiltersProperties {
  fields: readonly FilterField[];
  value: FilterValues;
  onChange: (key: string, value: string | string[]) => void;
  /**
  Shown when given: puts everything back.
  */
  onClear?: (() => void) | undefined;
  /**
  The words on the button that clears.
  */
  clearLabel?: string;
}

function ticked(value: FilterValues[string] | undefined): string[] {
  return typeof value === 'string' || value === undefined ? [] : [...value];
}

function typed(value: FilterValues[string] | undefined): string {
  return typeof value === 'string' ? value : '';
}

/**
The row of controls over a list that narrow it. A screen says what it can be
narrowed by with `fields` and keeps what it is narrowed to; the row decides
how each control looks.
*/
export function Filters({
  fields,
  value,
  onChange,
  onClear,
  clearLabel = 'Clear filters',
}: FiltersProperties) {
  return (
    <Group gap="md" align="flex-end" role="search">
      {fields.map((field) => {
        if (field.kind === 'search') {
          return (
            <TextInput
              key={field.key}
              label={field.label}
              placeholder={field.placeholder}
              value={typed(value[field.key])}
              onChange={(event) => {
                onChange(field.key, event.currentTarget.value);
              }}
            />
          );
        }
        if (field.kind === 'pick') {
          return (
            <NativeSelect
              key={field.key}
              label={field.label}
              value={typed(value[field.key])}
              data={[{ value: '', label: field.any }, ...field.options]}
              onChange={(event) => {
                onChange(field.key, event.currentTarget.value);
              }}
            />
          );
        }
        return (
          <Checkbox.Group
            key={field.key}
            label={field.label}
            value={ticked(value[field.key])}
            onChange={(next) => {
              onChange(field.key, next);
            }}
          >
            <Group gap="md" py="xs" align="center">
              {field.options.map((option) => (
                <Checkbox key={option.value} value={option.value} label={option.label} />
              ))}
            </Group>
          </Checkbox.Group>
        );
      })}
      {onClear ? (
        <Button kind="bare" onClick={onClear}>
          {clearLabel}
        </Button>
      ) : null}
    </Group>
  );
}
