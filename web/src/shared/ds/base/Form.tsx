import {
  ColorInput,
  Group,
  Input,
  NativeSelect,
  NumberInput,
  PasswordInput,
  Stack,
  Switch,
  Textarea,
  TextInput,
} from '@mantine/core';
import { DateInput, TimePicker } from '@mantine/dates';
import { IconCheck } from '@tabler/icons-react';
import { useState } from 'react';
import type { ReactNode, SyntheticEvent } from 'react';
import { PersonAvatar } from '../people/PersonAvatar';
import { Icon } from './Icon';
import { Button } from './Button';
import { Callout } from './Callout';
import { Panel } from './Panel';
import { Text } from './Text';

type KeysOf<Values, Value> = {
  [Key in keyof Values]-?: Values[Key] extends Value ? Key : never;
}[keyof Values] &
  string;

interface Shown<Values> {
  /**
  Asks this only when it applies: a field that depends on another's answer.
  Left out, it is always asked. A field that is not asked is not checked.
  */
  isShown?: (values: Values) => boolean;
}

interface WordsField<Values> extends Shown<Values> {
  kind: 'text' | 'textarea' | 'secret' | 'color';
  key: KeysOf<Values, string>;
  label: string;
  description?: string;
  isRequired?: boolean;
  /**
  What a filled-in value has to look like, and what to say when it does not.
  */
  pattern?: RegExp;
  patternError?: string;
  /**
  For a colour: the only ones that can be picked, which may depend on what
  is being filled in (the ones nobody else has). Left out, any colour can be.
  */
  swatches?: readonly string[] | ((draft: Values) => readonly string[]);
}

interface MomentField<Values> extends Shown<Values> {
  /**
  A day (`YYYY-MM-DD`) or a time of day (`HH:MM`, 24 hour), as plain strings.
  */
  kind: 'date' | 'time';
  key: KeysOf<Values, string>;
  label: string;
  description?: string;
  isRequired?: boolean;
}

interface ChoiceField<Values> extends Shown<Values> {
  kind: 'select';
  key: KeysOf<Values, string>;
  label: string;
  options: readonly (string | { value: string; label: string })[];
}

interface NumberField<Values> extends Shown<Values> {
  kind: 'number';
  key: KeysOf<Values, number>;
  label: string;
  min: number;
  max: number;
}

interface SwitchField<Values> extends Shown<Values> {
  kind: 'switch';
  key: KeysOf<Values, boolean>;
  label: string;
  description?: string;
}

interface PeopleField<Values> extends Shown<Values> {
  kind: 'people';
  key: KeysOf<Values, readonly number[]>;
  label: string;
  description?: string;
  /**
  Who to offer. The design system cannot read the family, so the screen gives it.
  */
  people: readonly { id: number; name: string; color: string }[];
}

/**
One input of a form: what it asks, which value it fills in, and what makes
an answer wrong.
*/
export type FormField<Values> =
  | WordsField<Values>
  | MomentField<Values>
  | ChoiceField<Values>
  | NumberField<Values>
  | SwitchField<Values>
  | PeopleField<Values>;

function problemWith<Values>(field: FormField<Values>, value: unknown): string | undefined {
  switch (field.kind) {
    case 'text':
    case 'textarea':
    case 'secret':
    case 'color': {
      const words = typeof value === 'string' ? value.trim() : '';
      if (words === '') return field.isRequired ? `${field.label} is needed` : undefined;
      if (field.pattern && !field.pattern.test(words)) return field.patternError ?? 'Check this';
      return undefined;
    }
    case 'date':
    case 'time': {
      const text = typeof value === 'string' ? value : '';
      if (text === '') return field.isRequired ? `${field.label} is needed` : undefined;
      const isRight =
        field.kind === 'date'
          ? /^\d{4}-\d{2}-\d{2}$/.test(text) && !Number.isNaN(Date.parse(`${text}T00:00`))
          : /^([01]\d|2[0-3]):[0-5]\d$/.test(text);
      if (isRight) return undefined;
      return field.kind === 'date' ? 'Pick a day' : 'Pick a time';
    }
    case 'number': {
      const isInRange = typeof value === 'number' && value >= field.min && value <= field.max;
      return isInRange ? undefined : `A whole number from ${field.min} to ${field.max}`;
    }
    case 'select':
    case 'switch':
    case 'people': {
      return undefined;
    }
  }
}

interface FieldInputProperties<Values> {
  field: FormField<Values>;
  draft: Values;
  error: string | undefined;
  onChange: (next: Values) => void;
}

function FieldInput<Values>({ field, draft, error, onChange }: FieldInputProperties<Values>) {
  const value: unknown = draft[field.key];
  const words = typeof value === 'string' ? value : '';
  const write = (next: string | number | boolean | readonly number[]) => {
    onChange({ ...draft, [field.key]: next });
  };
  switch (field.kind) {
    case 'text': {
      return (
        <TextInput
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          value={words}
          error={error}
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
          minRows={2}
          value={words}
          error={error}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'secret': {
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
      const offered = typeof field.swatches === 'function' ? field.swatches(draft) : field.swatches;
      return (
        <ColorInput
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          format="hex"
          swatches={[...(offered ?? [])]}
          {...(offered && {
            withPicker: false,
            withEyeDropper: false,
            disallowInput: true,
            closeOnColorSwatchClick: true,
          })}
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
          valueFormat="ddd D MMM YYYY"
          clearable={field.isRequired !== true}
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
          withDropdown
          value={words}
          error={error}
          onChange={write}
        />
      );
    }
    case 'select': {
      return (
        <NativeSelect
          label={field.label}
          data={[...field.options]}
          value={words}
          onChange={(event) => {
            write(event.currentTarget.value);
          }}
        />
      );
    }
    case 'number': {
      return (
        <NumberInput
          label={field.label}
          required
          allowDecimal={false}
          min={field.min}
          max={field.max}
          value={typeof value === 'number' && !Number.isNaN(value) ? value : ''}
          error={error}
          onChange={(next) => {
            write(typeof next === 'number' ? next : NaN);
          }}
        />
      );
    }
    case 'people': {
      const picked = Array.isArray(value)
        ? value.filter((each): each is number => typeof each === 'number')
        : [];
      return (
        <Input.Wrapper label={field.label} description={field.description}>
          <Stack gap="xs" mt="xs" role="group" aria-label={field.label}>
            {field.people.map((person) => {
              const isPicked = picked.includes(person.id);
              return (
                <Panel
                  key={person.id}
                  component="button"
                  type="button"
                  kind={isPicked ? 'accent' : 'outlined'}
                  p="xs"
                  aria-pressed={isPicked}
                  aria-label={person.name}
                  onClick={() => {
                    write(
                      isPicked ? picked.filter((id) => id !== person.id) : [...picked, person.id],
                    );
                  }}
                >
                  <Group gap="sm" wrap="nowrap">
                    <PersonAvatar name={person.name} color={person.color} />
                    <Text kind={isPicked ? 'strong' : 'body'} flex={1} ta="start">
                      {person.name}
                    </Text>
                    {isPicked ? <Icon of={IconCheck} /> : null}
                  </Group>
                </Panel>
              );
            })}
          </Stack>
        </Input.Wrapper>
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
  a form they have not finished.
  */
  onSubmit: (value: Values) => void;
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
  The submit is on its way: the button waits.
  */
  isBusy?: boolean;
  /**
  Anything between the fields and the buttons that is not a field.
  */
  children?: ReactNode;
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
  children,
}: FormProperties<Values>) {
  const [hasTried, setHasTried] = useState(false);
  const asked = fields.filter((field) => field.isShown?.(value) ?? true);
  const problems = asked.map((field) => problemWith(field, value[field.key]));
  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    if (problems.some((problem) => problem !== undefined)) {
      setHasTried(true);
      return;
    }
    onSubmit(value);
  };
  return (
    <form noValidate onSubmit={submit}>
      <Stack gap="md">
        {asked.map((field, index) => (
          <FieldInput
            key={field.key}
            field={field}
            draft={value}
            error={hasTried ? problems[index] : undefined}
            onChange={onChange}
          />
        ))}
        {children}
        {error ? (
          <Callout kind="error" title="That did not work">
            {error}
          </Callout>
        ) : null}
        <Group justify="flex-end">
          {onCancel ? (
            <Button kind="quiet" onClick={onCancel}>
              Cancel
            </Button>
          ) : null}
          <Button type="submit" disabled={isBusy}>
            {submitLabel}
          </Button>
        </Group>
      </Stack>
    </form>
  );
}
