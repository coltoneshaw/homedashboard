import {
  ColorInput,
  Group,
  NativeSelect,
  NumberInput,
  PasswordInput,
  Stack,
  Switch,
  Textarea,
  TextInput,
} from '@mantine/core';
import { useState } from 'react';
import type { ReactNode, SyntheticEvent } from 'react';
import { Button } from './Button';
import { Callout } from './Callout';

type KeysOf<Values, Value> = {
  [Key in keyof Values]-?: Values[Key] extends Value ? Key : never;
}[keyof Values] &
  string;

interface WordsField<Values> {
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
  swatches?: readonly string[];
}

interface ChoiceField<Values> {
  kind: 'select';
  key: KeysOf<Values, string>;
  label: string;
  options: readonly (string | { value: string; label: string })[];
}

interface NumberField<Values> {
  kind: 'number';
  key: KeysOf<Values, number>;
  label: string;
  min: number;
  max: number;
}

interface SwitchField<Values> {
  kind: 'switch';
  key: KeysOf<Values, boolean>;
  label: string;
  description?: string;
}

/**
One input of a form: what it asks, which value it fills in, and what makes
an answer wrong.
*/
export type FormField<Values> =
  | WordsField<Values>
  | ChoiceField<Values>
  | NumberField<Values>
  | SwitchField<Values>;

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
    case 'number': {
      const isInRange = typeof value === 'number' && value >= field.min && value <= field.max;
      return isInRange ? undefined : `A whole number from ${field.min} to ${field.max}`;
    }
    case 'select':
    case 'switch': {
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
  const write = (next: string | number | boolean) => {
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
      return (
        <ColorInput
          label={field.label}
          description={field.description}
          required={field.isRequired === true}
          format="hex"
          swatches={[...(field.swatches ?? [])]}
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
  const problems = fields.map((field) => problemWith(field, value[field.key]));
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
        {fields.map((field, index) => (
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
