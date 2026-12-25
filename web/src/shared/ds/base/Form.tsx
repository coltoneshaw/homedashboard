import {
  Autocomplete,
  Box,
  ColorInput,
  ColorSwatch,
  Flex,
  Checkbox,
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
import { PersonAvatar } from '../people/PersonAvatar';
import { pick } from '../internal/pick';
import press from '../internal/press.module.css';
import groupFields from './GroupFields.module.css';
import classes from './Swatch.module.css';
import { Icon } from './Icon';
import type { IconPicture } from './Icon';
import { Button } from './Button';
import { IconButton } from './IconButton';
import { NumberField } from './NumberField';
import { Callout } from './Callout';
import { Panel } from './Panel';
import { useIsInDialog } from './inDialog';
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
  The field is shown and cannot be typed in (text, textarea and secret alike; a screen reader
  says it is disabled): the screen says why beside it.
  */
  isDisabled?: boolean;
  /**
  A secret that is a key or token rather than a PIN: the plain keyboard, no
  show button, and nothing the browser may remember.
  */
  isKey?: boolean;
  /**
  For a key, a one-line text or a textarea: the most it can hold, so a longer one is never typed or sent.
  */
  maxLength?: number;
  /**
  For a textarea: how many lines tall it is at least. Two when left out.
  */
  rows?: number;
  /**
  For a textarea: a short example shown while it is empty, such as "add milk to the groceries".
  */
  placeholder?: string;
  /**
  For a color: the only ones that can be picked, which may depend on what
  is being filled in (the ones nobody else has). Left out, any color can be.
  */
  swatches?:
    | readonly (string | { name: string; value: string })[]
    | ((draft: Values) => readonly (string | { name: string; value: string })[]);
  /**
  For a color with `swatches`: the ones someone else has, as a color and that
  person's name. They are drawn dimmed with the person's initial, named "Teal, taken by Alex",
  and cannot be picked.
  */
  taken?:
    | readonly { color: string; name: string }[]
    | ((draft: Values) => readonly { color: string; name: string }[]);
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
  /**
  Sits beside the field after it when there is room, as a start beside its
  end; on a phone they stack.
  */
  isPaired?: boolean;
}

interface ChoiceBase<Values> extends Shown<Values> {
  kind: 'select';
  key: KeysOf<Values, string>;
  label: string;
  /**
  A long list: the person types to narrow it, and can pick only what is in it.
  */
  isSearchable?: boolean;
  /**
  A few things to pick between, each a big press with its icon beside its words, one
  picked. Only for options with a `label`; each may have an `icon`.
  */
  isBig?: boolean;
  /**
  A line under the label, and a choice that is shown and cannot be changed
  yet: the line says why.
  */
  description?: string;
  isDisabled?: boolean;
}

interface PickedOption {
  value: string;
  label: string;
  /**
  Drawn beside the words when the field is `isBig`.
  */
  icon?: IconPicture;
}

interface PickedChoice<Values> extends ChoiceBase<Values> {
  /**
  What can be picked. A function gives the options for the draft as it
  stands: a choice that depends on an earlier answer.
  */
  options:
    | readonly (string | PickedOption)[]
    | ((draft: Values) => readonly (string | PickedOption)[]);
  isOpenEnded?: false;
}

interface OpenChoice<Values> extends ChoiceBase<Values> {
  /**
  The options are suggestions and any typed name can be held (pick Squat, or type "Landmine
  press"). A typed name is trimmed, kept to `maxLength`, and when it matches an option apart from
  its case it becomes that option, so "squat" is Squat and not a second lift. This is also done
  when the form is sent, so Enter in the box sends the same. Typed, the held value is the name as
  a string, so the options are plain names: a name with another label has no place here.
  */
  isOpenEnded: true;
  options: readonly string[] | ((draft: Values) => readonly string[]);
  maxLength?: number;
}

type ChoiceField<Values> = PickedChoice<Values> | OpenChoice<Values>;

interface NumberField<Values> extends Shown<Values> {
  kind: 'number';
  key: KeysOf<Values, number>;
  label: string;
  min: number;
  max: number;
}

interface AmountField<Values> extends Shown<Values> {
  /**
  A number that may be left empty: a weight, a count of reps, a time. The draft holds it as a
  plain string, empty when nothing is typed (never "0"), so a screen sends nothing for it. Made
  for a group row, where every value is a string.
  */
  kind: 'amount';
  key: KeysOf<Values, string>;
  label: string;
  description?: string;
  isRequired?: boolean;
  /**
  The least and the most, in what the person sees and types.
  */
  min: number;
  max: number;
  /**
  What the arrows step by. Default 1.
  */
  step?: number;
  /**
  Said at the end of the box: "lb", "min".
  */
  unit?: string;
  /**
  A word drawn in place of nothing and of 0 while the box is not being typed in: "Body" for a lift
  with no weight added. Typing a number replaces it. What is held does not change: `""` for empty,
  `"0"` for a typed 0, and the screen reads the two as it needs.
  */
  zeroLabel?: string;
  /**
  Shown number times `scale` is what the draft holds: 10 for a weight kept in tenths of a pound
  (250 lb is held as "2500"), 100 for miles in hundredths. A power of ten; default 1. The person
  never sees the scaled number, and decimals are typed up to what the scale holds.
  */
  scale?: number;
}

interface DurationField<Values> extends Shown<Values> {
  /**
  A length of time typed as minutes and seconds ("9:01"), or hours too ("1:02:05"), and held as whole seconds in a plain
  string ("541"), empty when nothing is typed. Plain digits are seconds. Made for a group row.
  */
  kind: 'duration';
  key: KeysOf<Values, string>;
  label: string;
  description?: string;
  isRequired?: boolean;
  /**
  The shortest and longest, in seconds.
  */
  min: number;
  max: number;
}

/**
A field of a set. Its `isShown` sees the set and the row the sets sit in, so a set's reps or
seconds can follow the row's own choice.
*/
type InSet<Field, Row> = Field extends unknown
  ? Omit<Field, 'isShown'> & { isShown?: (set: SetRow, row: Row) => boolean }
  : never;

interface FigureField<Values> extends Shown<Values> {
  /**
  A figure the form works out and shows, not an input: "Pace 9:01 per mile" beside a time. It
  holds nothing in the draft and is read as plain text. Left out while `value` gives nothing.
  */
  kind: 'figure';
  /**
  Names the figure for the form (not a draft key).
  */
  key: string;
  /**
  Said quietly over the figure; empty when the figure's words say it all, drawn on one line.
  */
  label: string;
  /**
  The words to show, from the values of the form (or of the row, in a group row).
  */
  value: (values: Values) => string | undefined;
}

interface SetsField<Values> extends Shown<Values> {
  /**
  A nested list of rows inside a group row: "Each set", one row per set. Closed, it is a quiet
  button on the row; opened, it shows the sets with an add and a remove on each. The draft holds
  it as an array of plain-word records. Only for a group row.
  */
  kind: 'sets';
  key: KeysOf<Values, readonly SetRow[]>;
  /**
  The words on the button that opens it: "Each set".
  */
  label: string;
  /**
  What one set is called, lower case: a set is named "Set 3" and its remove "Remove set 3".
  */
  rowName: string;
  addLabel: string;
  /**
  The words on the button that closes it and clears the sets: "Same every set".
  */
  closeLabel: string;
  /**
  The most sets, and what is said at the most.
  */
  max: number;
  maxNote: string;
  /**
  What a new set starts as: every key of the set, empty.
  */
  blank: SetRow;
  /**
  What one set asks: a column each in one row at every width, named once above the rows.
  */
  fields: readonly InSet<
    | AmountField<SetRow>
    | DurationField<SetRow>
    | (WordsField<SetRow> & { kind: 'text' })
    | ChoiceField<SetRow>,
    Values
  >[];
  /**
  The sets to start with when it is opened empty, from the row it sits in: five sets of five
  from a row that says "5 sets, 5 reps". Left out, it opens with none.
  */
  starts?: (row: Values) => readonly SetRow[];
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
  /**
  Someone must be picked; a function says when, from the draft.
  */
  isRequired?: boolean | ((draft: Values) => boolean);
  /**
  Another people field: whoever is picked here is taken out of it, so nobody
  is in both.
  */
  takesFrom?: KeysOf<Values, readonly number[]>;
}

interface ChoicesField<Values> extends Shown<Values> {
  kind: 'choices';
  key: KeysOf<Values, readonly string[]>;
  label: string;
  description?: string;
  isRequired?: boolean;
  /**
  What can be picked, any number of them. Options that share a `group` sit
  under its heading, in the order given; options with no group come first.
  The field writes only values that are among these.
  */
  options: readonly ChoiceOption[];
}

interface ChoiceOption {
  value: string;
  label: string;
  group?: string;
}

/**
One row of a repeated group: plain words, each under its field's own key.
Declare the draft's row as `Record<'text' | 'days', string>` (its keys), not an `interface`.
*/
type GroupRow = Record<string, string | readonly SetRow[]>;

/**
One set of a row's nested list: plain words under its field's keys, like a group row without a list.
*/
type SetRow = Record<string, string>;

/**
What one row of a group can ask: words, a day or a time, a choice, an optional number or a nested list of sets. Its keys
are the row's own, so a key the row does not have does not compile.
*/
type RowField<Row> =
  | WordsField<Row>
  | MomentField<Row>
  | ChoiceField<Row>
  | AmountField<Row>
  | DurationField<Row>
  | FigureField<Row>
  | SetsField<Row>;

interface GroupBase<Values> extends Shown<Values> {
  kind: 'group';
  /**
  The heading over the rows: "Get-ahead steps".
  */
  label: string;
  /**
  A quiet line under the heading: what the rows are for.
  */
  description?: string;
  /**
  What one row is called, lower case: "step". A row is named "Step 2", and its
  remove button "Remove step 2".
  */
  rowName: string;
  /**
  The words on the button after the last row: "Add a step".
  */
  addLabel: string;
  /**
  The most rows. At the most the add button is off and `maxNote` is said.
  */
  max: number;
  /**
  Said at the most: "Ten steps at most".
  */
  maxNote: string;
}

/**
A repeated group for each key of the draft that holds a list of rows. The row
is the list's element type, so `fields` and `blank` are checked against it.
*/
type GroupFieldFor<Values> = {
  [Key in keyof Values & string]-?: Values[Key] extends readonly GroupRow[]
    ? GroupBase<Values> & {
        /**
        The draft's list of rows.
        */
        key: Key;
        /**
        What one row asks. They sit side by side from 768 wide and stack below;
        each is checked by its own rules, and `isShown` sees the row.
        */
        fields: readonly RowField<RowOf<Values[Key]>>[];
        /**
        What a new row starts with: every key of the row, empty.
        */
        blank: RowOf<Values[Key]>;
        /**
        A quiet line under a row's fields, from the row: "Last 5 x 5 at 245". The caller works it
        out (from what it has fetched); the form never fetches. Nothing is drawn for undefined.
        */
        note?: (row: RowOf<Values[Key]>) => string | undefined;
      }
    : never;
}[keyof Values & string];

type RowOf<List> = List extends readonly (infer Row)[] ? Row : never;

/**
A group as the form draws it, once its row is no longer a type parameter.
*/
interface GroupSpec extends GroupBase<GroupRow> {
  fields: readonly FormField<GroupRow>[];
  blank: GroupRow;
  note?: (row: GroupRow) => string | undefined;
}

// What each arrow key does in a radio group: back or forward one.
const ARROWS: Record<string, number | undefined> = {
  ArrowLeft: -1,
  ArrowUp: -1,
  ArrowRight: 1,
  ArrowDown: 1,
};

// A swatch is a touch-sized target; the circle leaves room around it for its ring.
const SWATCH_GAP = 8;

/**
One input of a form: what it asks, which value it fills in, and what makes
an answer wrong.
*/
export type FormField<Values> =
  | WordsField<Values>
  | MomentField<Values>
  | ChoiceField<Values>
  | NumberField<Values>
  | AmountField<Values>
  | DurationField<Values>
  | FigureField<Values>
  | SetsField<Values>
  | SwitchField<Values>
  | PeopleField<Values>
  | ChoicesField<Values>
  | GroupFieldFor<Values>;

/**
What a many-choice field holds that is still offered: a value no longer among
its options is not counted and is dropped on the next change.
*/
function offeredOf(options: readonly ChoiceOption[], value: unknown): readonly string[] {
  const held = Array.isArray(value) ? value : [];
  return options.map((option) => option.value).filter((offered) => held.includes(offered));
}

/**
The options in the order they are drawn: those with no group first, then each
group in the order its first option was given.
*/
function groupsOf(options: readonly ChoiceOption[]) {
  const groups: { heading: string | undefined; options: ChoiceOption[] }[] = [
    { heading: undefined, options: [] },
  ];
  for (const option of options) {
    const found = groups.find((group) => group.heading === option.group);
    if (found) {
      found.options.push(option);
    } else {
      groups.push({ heading: option.group, options: [option] });
    }
  }
  return groups.filter((group) => group.options.length > 0);
}

function isNeeded<Values>(field: PeopleField<Values>, draft: Values): boolean {
  return typeof field.isRequired === 'function'
    ? field.isRequired(draft)
    : field.isRequired === true;
}

function problemWith<Values>(
  field: FormField<Values>,
  value: unknown,
  draft: Values,
): string | undefined {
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
    case 'amount': {
      const text = typeof value === 'string' ? value.trim() : '';
      if (text === '') return field.isRequired ? `${field.label} is needed` : undefined;
      const shown = Number(text) / (field.scale ?? 1);
      const isInRange =
        Number.isSafeInteger(Number(text)) && shown >= field.min && shown <= field.max;
      return isInRange ? undefined : `${field.label}: ${String(field.min)} to ${String(field.max)}`;
    }
    case 'duration': {
      const text = typeof value === 'string' ? value.trim() : '';
      if (text === '') return field.isRequired ? `${field.label} is needed` : undefined;
      if (!/^\d+$/.test(text)) return 'Type minutes and seconds, like 9:01';
      const seconds = Number(text);
      return seconds >= field.min && seconds <= field.max
        ? undefined
        : `${field.label}: ${clockOfSeconds(field.min)} to ${clockOfSeconds(field.max)}`;
    }
    case 'sets': {
      const spec = setsOf(field);
      const isWrong = setRowsOf(value).some((set) =>
        spec.fields.some(
          (each) =>
            (each.isShown?.(set, draft as unknown as GroupRow) ?? true) &&
            problemWith(inSetOf(each), set[each.key], set) !== undefined,
        ),
      );
      return isWrong ? `Check each ${spec.rowName}` : undefined;
    }
    case 'choices': {
      const isEmpty = offeredOf(field.options, value).length === 0;
      return isEmpty && field.isRequired ? `${field.label} is needed` : undefined;
    }
    case 'people': {
      const isEmpty = !Array.isArray(value) || value.length === 0;
      return isEmpty && isNeeded(field, draft) ? `${field.label} is needed` : undefined;
    }
    case 'group': {
      const spec = specOf(field);
      const isWrong = rowsOf(value).some((row) =>
        askedOf(spec, row).some((each) => problemWith(each, row[each.key], row) !== undefined),
      );
      return isWrong ? `Check each ${spec.rowName}` : undefined;
    }
    case 'select':
    case 'switch':
    case 'figure': {
      return undefined;
    }
  }
}

/**
The rows a group holds: a draft that is not a list of rows has none.
*/
function rowsOf(value: unknown): GroupRow[] {
  const held: unknown[] = Array.isArray(value) ? value : [];
  return held.filter((row): row is GroupRow => typeof row === 'object' && row !== null);
}

/**
The sets a nested list holds: a draft that is not a list of rows has none.
*/
function setRowsOf(value: unknown): SetRow[] {
  const held: unknown[] = Array.isArray(value) ? value : [];
  return held.filter((row): row is SetRow => typeof row === 'object' && row !== null);
}

/**
A field of a set as an ordinary field: its `isShown` is read first, by the caller, with the row.
*/
function inSetOf(each: SetsField<GroupRow>['fields'][number]): FormField<SetRow> {
  return each as unknown as FormField<SetRow>;
}

/**
A sets field without the row it sits in, once its row is no longer a type parameter.
*/
function setsOf(field: { kind: 'sets' }): SetsField<GroupRow> {
  return field as unknown as SetsField<GroupRow>;
}

/**
A group's own words and fields, without the draft it sits in. The form holds
every kind of draft at once, so this is the one place a group's row is read as
plain words.
*/
function specOf(field: { kind: 'group' }): GroupSpec {
  return field as unknown as GroupSpec;
}

/**
The fields of a group that apply to one row.
*/
function askedOf(spec: GroupSpec, row: GroupRow): readonly FormField<GroupRow>[] {
  return spec.fields.filter((each) => each.isShown?.(row) ?? true);
}

/**
The fields a group's row draws in its grid: all it asks but its sets, which go under.
*/
function fieldsOf(spec: GroupSpec, row: GroupRow): readonly FormField<GroupRow>[] {
  return askedOf(spec, row).filter((each) => each.kind !== 'sets');
}

/**
How many of a group's row's fields are numbers: two or more share a row of their own.
*/
function numbersOf(spec: GroupSpec, row: GroupRow): number {
  return fieldsOf(spec, row).filter((each) => each.kind === 'amount').length;
}

/**
Whole seconds as minutes and seconds: 541 is "9:01".
*/
function clockOfSeconds(seconds: number): string {
  const minutes = Math.floor(seconds / 60) % 60;
  const hours = Math.floor(seconds / 3600);
  const rest = String(seconds % 60).padStart(2, '0');
  return hours > 0
    ? `${String(hours)}:${String(minutes).padStart(2, '0')}:${rest}`
    : `${String(minutes)}:${rest}`;
}

/**
What the draft holds for what is typed in a duration: whole seconds for "9:01" or plain digits,
nothing for nothing, and what was typed for anything else so it can be called wrong.
*/
function secondsHeldOf(text: string): string {
  const typed = text.trim();
  const [, first, second, third] = /^(\d+):([0-5]\d)(?::([0-5]\d))?$/.exec(typed) ?? [];
  if (first === undefined || second === undefined) return typed;
  // "1:02:05" is hours, minutes and seconds; "9:01" is minutes and seconds.
  const [hours, minutes, seconds] =
    third === undefined
      ? [0, Number(first), Number(second)]
      : [Number(first), Number(second), Number(third)];
  return String(hours * 3600 + minutes * 60 + seconds);
}

/**
What a duration shows for what the draft holds: minutes and seconds, or what is held when it is not seconds.
*/
function durationShownOf(held: string): string {
  return /^\d+$/.test(held) ? clockOfSeconds(Number(held)) : held;
}

interface DurationInputProperties {
  field: Omit<DurationField<unknown>, 'key' | 'isShown'>;
  words: string;
  error: string | undefined;
  write: (next: string) => void;
  ariaLabel?: string;
}

/**
A length of time typed as "9:01"; what is typed stays as typed until the draft changes from outside.
*/
function DurationInput({ field, words, error, write, ariaLabel }: DurationInputProperties) {
  const [typed, setTyped] = useState(() => durationShownOf(words));
  const shown = secondsHeldOf(typed) === words ? typed : durationShownOf(words);
  return (
    <TextInput
      {...(ariaLabel === undefined
        ? { label: field.label, description: field.description }
        : { 'aria-label': ariaLabel })}
      required={field.isRequired === true}
      inputMode="numeric"
      placeholder="m:ss"
      value={shown}
      error={error}
      onChange={(event) => {
        setTyped(event.currentTarget.value);
        write(secondsHeldOf(event.currentTarget.value));
      }}
      // A valid time is drawn as the clock when the box is left, so 45 reads 0:45 and 90 reads 1:30.
      onBlur={() => {
        setTyped(durationShownOf(secondsHeldOf(shown)));
      }}
    />
  );
}

/**
A name typed into an open-ended choice, trimmed and, when it matches an option apart from its
case, that option.
*/
function settledName(typed: string, names: readonly string[]): string {
  const name = typed.trim();
  return names.find((each) => each.toLowerCase() === name.toLowerCase()) ?? name;
}

/**
The values as they are sent: an open-ended choice settled, in the form, in a group's rows and in
a row's sets.
*/
function settledOf<Values>(fields: readonly FormField<Values>[], values: Values): Values {
  let next = values;
  for (const field of fields) {
    const held: unknown = (values as Record<string, unknown>)[field.key];
    if (typeof held === 'string' && field.kind === 'select' && field.isOpenEnded) {
      const names = typeof field.options === 'function' ? field.options(values) : field.options;
      next = { ...next, [field.key]: settledName(held, names) };
    } else if ((field.kind === 'group' || field.kind === 'sets') && Array.isArray(held)) {
      const inner = field.fields as readonly FormField<GroupRow>[];
      next = {
        ...next,
        [field.key]: held.map((row: GroupRow) => settledOf(inner, row)),
      };
    }
  }
  return next;
}

/**
Nothing, or a zero: what a word for zero stands in for.
*/
function isZeroLike(held: string): boolean {
  return held === '' || Number(held) === 0;
}

// Said at an amount when a pasted number has a comma that could be a thousands mark or a point.
const COMMA_REFUSAL = 'Use a point for a decimal: 1.25';

interface AmountInputProperties {
  field: Omit<AmountField<unknown>, 'key' | 'isShown'>;
  words: string;
  error: string | undefined;
  write: (next: string) => void;
  ariaLabel?: string;
}

/**
What the draft holds for what is typed: empty for nothing, else the typed number times the scale.
*/
function heldOf(typed: string | number, scale: number): string {
  const isNothing = typed === '' || Number.isNaN(Number(typed));
  return isNothing ? '' : String(Math.round(Number(typed) * scale));
}

/**
What an amount shows for what the draft holds: the held number divided by the scale, or nothing.
*/
function amountShownOf(held: string, scale: number): string | number {
  return held === '' || Number.isNaN(Number(held)) ? '' : Number(held) / scale;
}

/**
An optional number, shown as the person thinks of it (250 lb) and held as the wire has it
("2500"). What is typed stays as typed ("2." keeps its point) until the draft changes from outside.
*/
function AmountInput({ field, words, error, write, ariaLabel }: AmountInputProperties) {
  const { scale = 1 } = field;
  const decimals = Math.round(Math.log10(scale));
  const [typed, setTyped] = useState<string | number>(() =>
    field.zeroLabel !== undefined && isZeroLike(words) ? '' : amountShownOf(words, scale),
  );
  const [refusal, setRefusal] = useState('');
  const box = useRef<HTMLDivElement>(null);
  // A native listener: the paste has to be stopped before the number box reads it.
  useEffect(() => {
    const around = box.current;
    if (!around) return;
    const refuse = (event: ClipboardEvent) => {
      // "1,250" could be one thousand two hundred fifty or 1.25: it is not guessed at.
      if (!/,.*,|,\d{3}(?!\d)/.test(event.clipboardData?.getData('text/plain') ?? '')) return;
      event.preventDefault();
      event.stopPropagation();
      setRefusal(COMMA_REFUSAL);
    };
    around.addEventListener('paste', refuse, { capture: true });
    return () => {
      around.removeEventListener('paste', refuse, { capture: true });
    };
  }, []);
  const shownTyped = heldOf(typed, scale) === words ? typed : amountShownOf(words, scale);
  // A word for zero stands in for nothing and for 0 until a number is typed over it.
  const isWord = field.zeroLabel !== undefined && isZeroLike(words) && typed === '';
  const shown = isWord ? '' : shownTyped;
  return (
    <div ref={box}>
      <NumberField
        {...(ariaLabel === undefined
          ? { label: field.label, description: field.description }
          : { 'aria-label': ariaLabel, hideControls: true })}
        required={field.isRequired === true}
        allowDecimal={decimals > 0}
        decimalScale={decimals}
        allowNegative={field.min < 0}
        min={field.min}
        max={field.max}
        step={field.step ?? 1}
        // Out of range is said under the field when the form is sent, not quietly changed.
        clampBehavior="none"
        value={shown}
        error={refusal === '' ? error : refusal}
        {...(isWord && { placeholder: field.zeroLabel })}
        onBlur={() => {
          // Left at nothing or 0, the word comes back.
          if (field.zeroLabel !== undefined && isZeroLike(words)) setTyped('');
        }}
        {...(field.unit !== undefined &&
          ariaLabel === undefined && {
            rightSection: (
              <Text size="sm" tone="quiet">
                {field.unit}
              </Text>
            ),
            // As wide as its letters ('lb', 'min', 'km/h'), never touching the edge.
            rightSectionWidth: `calc(${String(field.unit.length)}ch + var(--mantine-spacing-md))`,
            rightSectionPointerEvents: 'none' as const,
          })}
        onChange={(next) => {
          setRefusal('');
          setTyped(next);
          write(heldOf(next, scale));
        }}
      />
    </div>
  );
}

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

interface ChoicesInputProperties {
  field: Omit<ChoicesField<unknown>, 'key' | 'isShown'>;
  value: unknown;
  error: string | undefined;
  write: (next: readonly string[]) => void;
}

function ChoicesInput({ field, value, error, write }: ChoicesInputProperties) {
  const headingId = useId();
  const picked = offeredOf(field.options, value);
  const toggle = (choice: string) => {
    const next = picked.includes(choice)
      ? picked.filter((each) => each !== choice)
      : [...picked, choice];
    write(offeredOf(field.options, next));
  };
  return (
    <Input.Wrapper
      label={field.label}
      description={field.description}
      required={field.isRequired === true}
      error={error}
    >
      {field.options.length === 0 ? (
        <Text size="sm" tone="quiet" mt="xs">
          Nothing to choose from yet.
        </Text>
      ) : (
        // Every choice at its full height: the form or its dialog scrolls, never the list
        // inside it, so a finger on the list moves the page.
        <Stack gap="sm" mt="xs" role="group" aria-label={field.label}>
          {groupsOf(field.options).map((group, index) => (
            <Stack
              key={group.heading ?? ''}
              gap="xs"
              {...(group.heading !== undefined && {
                role: 'group',
                'aria-labelledby': `${headingId}-${String(index)}`,
              })}
            >
              {group.heading === undefined ? null : (
                <Text kind="label" size="sm" id={`${headingId}-${String(index)}`}>
                  {group.heading}
                </Text>
              )}
              {group.options.map((option) => {
                const isPicked = picked.includes(option.value);
                return (
                  <Panel
                    key={option.value}
                    component="button"
                    type="button"
                    kind={isPicked ? 'accent' : 'outlined'}
                    p="xs"
                    className={pick(press, 'tall')}
                    role="checkbox"
                    aria-checked={isPicked}
                    onClick={() => {
                      toggle(option.value);
                    }}
                  >
                    <Group gap="sm" wrap="nowrap">
                      <Checkbox.Indicator checked={isPicked} radius="xs" />
                      <Text kind={isPicked ? 'strong' : 'body'} flex={1} ta="start">
                        {option.label}
                      </Text>
                    </Group>
                  </Panel>
                );
              })}
            </Stack>
          ))}
        </Stack>
      )}
    </Input.Wrapper>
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
          <Group gap="xs" mt="xs" role="group" aria-label={field.label}>
            {field.people.map((person) => {
              const isPicked = picked.includes(person.id);
              return (
                <Panel
                  key={person.id}
                  component="button"
                  type="button"
                  kind={isPicked ? 'accent' : 'outlined'}
                  px="xs"
                  py="xs"
                  aria-pressed={isPicked}
                  aria-label={person.name}
                  onClick={() => {
                    const next = isPicked
                      ? picked.filter((id) => id !== person.id)
                      : [...picked, person.id];
                    const other = field.takesFrom;
                    const there: unknown = other === undefined ? undefined : draft[other];
                    if (other === undefined || isPicked || !Array.isArray(there)) {
                      write(next);
                      return;
                    }
                    onChange({
                      ...draft,
                      [field.key]: next,
                      [other]: there.filter((id) => id !== person.id),
                    });
                  }}
                >
                  <Group gap="xs" wrap="nowrap">
                    <PersonAvatar name={person.name} color={person.color} />
                    <Text kind={isPicked ? 'strong' : 'body'}>{person.name}</Text>
                    {isPicked ? <Icon of={IconCheck} /> : null}
                  </Group>
                </Panel>
              );
            })}
          </Group>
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
  const refusal = error ? (
    <Callout kind="error" title="That did not work">
      {error}
    </Callout>
  ) : null;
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
