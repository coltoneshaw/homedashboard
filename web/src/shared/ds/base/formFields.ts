import type { ReactNode } from 'react';
import type { IconPicture } from './Icon';
import type { Repeat } from './repeat';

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
  end. On a phone a day pair stacks; two times stay side by side.
  */
  isPaired?: boolean;
  /**
  What an empty day reads, as "No day" where a day may be left out.
  */
  placeholder?: string;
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
  /**
  Options that share a group sit under its name, after the options with none.
  */
  group?: string;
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

interface WholeNumberField<Values> extends Shown<Values> {
  kind: 'number';
  key: KeysOf<Values, number>;
  label: string;
  min: number;
  max: number;
}

export interface AmountField<Values> extends Shown<Values> {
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
  The number nothing stands for: 45 for a barbell in pounds. Nothing held shows it, so the
  arrows step from it; typing it holds nothing again, and once it differs a button puts it back.
  */
  normal?: number;
  /**
  Shown number times `scale` is what the draft holds: 10 for a weight kept in tenths of a pound
  (250 lb is held as "2500"), 100 for miles in hundredths. A power of ten; default 1. The person
  never sees the scaled number, and decimals are typed up to what the scale holds.
  */
  scale?: number;
}

export interface DurationField<Values> extends Shown<Values> {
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

export interface SetsField<Values> extends Shown<Values> {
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

export interface PeopleField<Values> extends Shown<Values> {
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

export interface ChoicesField<Values> extends Shown<Values> {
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

export interface ChoiceOption {
  value: string;
  label: string;
  group?: string;
}

/**
One row of a repeated group: plain words, each under its field's own key.
Declare the draft's row as `Record<'text' | 'days', string>` (its keys), not an `interface`.
*/
export type GroupRow = Record<string, string | readonly SetRow[]>;

/**
One set of a row's nested list: plain words under its field's keys, like a group row without a list.
*/
export type SetRow = Record<string, string>;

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
export interface GroupSpec extends GroupBase<GroupRow> {
  fields: readonly FormField<GroupRow>[];
  blank: GroupRow;
  note?: (row: GroupRow) => string | undefined;
}
/**
How often, like a calendar: a short list read from the start day, and Custom. Its value is the
rule, or null for once.
*/
interface RepeatField<Values> extends Shown<Values> {
  kind: 'repeat';
  key: KeysOf<Values, Repeat | null>;
  label: string;
  description?: string;
  /**
  The first day, YYYY-MM-DD, read from the draft.
  */
  start: (draft: Values) => string;
  /**
  A chore or a to-do: a week or a month may mean any day in it.
  */
  isAnyDay?: boolean;
}

/**
One input of a form: what it asks, which value it fills in, and what makes
an answer wrong.
*/
export type FormField<Values> =
  | WordsField<Values>
  | MomentField<Values>
  | ChoiceField<Values>
  | WholeNumberField<Values>
  | AmountField<Values>
  | DurationField<Values>
  | FigureField<Values>
  | SetsField<Values>
  | SwitchField<Values>
  | PeopleField<Values>
  | ChoicesField<Values>
  | RepeatField<Values>
  | GroupFieldFor<Values>;

/**
What one field is drawn with: the field, the values it is part of and what to do with a change.
*/
export interface FieldInputProperties<Values> {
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

/**
The form's own field input, handed to a row or a set that draws fields inside it.
*/
export type FieldDrawer = <Values>(properties: FieldInputProperties<Values>) => ReactNode;
