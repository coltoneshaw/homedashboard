import { useState } from 'react';
import type { ComponentType } from 'react';
import { Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { Output, OutputAsk } from '@/lib/wire';
import { parseAsk } from './followAsk';
import type { Metric } from './metric';
import { useFamily } from './useFamily';
import { useFollowable } from './useFollowed';
import { useOutputList } from './useOutputs';
import { useRegistry } from './registry';
import type { SettingsProperties } from './widget';

type KeysOf<Values, Value> = {
  [Key in keyof Values]-?: Values[Key] extends Value ? Key : never;
}[keyof Values] &
  string;

/**
Links the tile to a number another module keeps: a budget category, a
savings pot, the miles someone ran this week. The setting holds that
number's id, the output it asks for (`OutputAsk`), or '' when the tile is
kept by hand. The tile reads it with `useFollowed`.
*/
interface FollowField<Settings> {
  /**
  Asks this only when it applies. Left out, it is always asked.
  */
  isShown?: (settings: Settings) => boolean;
  kind: 'follow';
  key: KeysOf<Settings, string | OutputAsk>;
  label: string;
  description?: string;
  /**
  Offer only numbers of these kinds, in the publishing module's words
  ('limit'). Left out, every number there is.
  */
  kinds?: readonly Metric['kind'][];
  /**
  Offer the outputs the modules read as well (GET /outputs), with whose and
  over what span when the output asks it.
  */
  offersOutputs?: boolean;
  /**
  Offer only outputs that answer day by day, over this week or this month, and
  ask for their days. Only with `offersOutputs`.
  */
  isByDay?: boolean;
}

/**
Narrows the tile to some of the family, picked by face. The setting holds
their ids; none picked is for the widget to read, usually as everyone.
*/
interface FamilyField<Settings> {
  /**
  Asks this only when it applies. Left out, it is always asked.
  */
  isShown?: (settings: Settings) => boolean;
  kind: 'people';
  key: KeysOf<Settings, readonly number[]>;
  label: string;
  description?: string;
}

/**
One thing a parent can set on a tile: any field a form has, or one of the
two only a board can fill in, because it knows the family and what every
module publishes.
*/
export type SettingField<Settings> =
  | Exclude<
      FormField<Settings>,
      { kind: 'people' | 'choices' | 'group' | 'amount' | 'duration' | 'figure' | 'sets' }
    >
  | FollowField<Settings>
  | FamilyField<Settings>;

/**
One stored value as its field allows it, or undefined when it is not one:
the wrong type, out of range, or not among the choices.
*/
function kept<Settings>(field: SettingField<Settings>, value: unknown) {
  switch (field.kind) {
    case 'text':
    case 'textarea':
    case 'secret':
    case 'color': {
      if (typeof value !== 'string') return undefined;
      const isRight = value === '' || !field.pattern || field.pattern.test(value);
      return isRight ? value : undefined;
    }
    case 'date':
    case 'time': {
      if (typeof value !== 'string') return undefined;
      const isRight =
        field.kind === 'date'
          ? /^\d{4}-\d{2}-\d{2}$/.test(value)
          : /^([01]\d|2[0-3]):[0-5]\d$/.test(value);
      return value === '' || isRight ? value : undefined;
    }
    case 'select': {
      // Options that depend on a draft are checked by the form that owns the draft.
      const isOffered =
        typeof field.options === 'function' ||
        field.options.some(
          (option) => (typeof option === 'string' ? option : option.value) === value,
        );
      return typeof value === 'string' && isOffered ? value : undefined;
    }
    case 'number': {
      const isInRange =
        typeof value === 'number' &&
        Number.isSafeInteger(value) &&
        value >= field.min &&
        value <= field.max;
      return isInRange ? value : undefined;
    }
    case 'switch': {
      return typeof value === 'boolean' ? value : undefined;
    }
    // What it follows may have gone since; the tile finds that out when it reads it.
    case 'follow': {
      return typeof value === 'string' ? value : parseAsk(value);
    }
    case 'people': {
      return Array.isArray(value)
        ? value.filter((each): each is number => Number.isSafeInteger(each))
        : undefined;
    }
  }
}

/**
A follow field is drawn as a select of what there is to link to and, for an
output, two more asks under its own key: whose (`~whose`) and over what span
(`~over`). The form holds them in the draft beside the settings, and the
select holds an output as `output:` and its key; `fromDraft` makes the one
link the tile keeps. These fields are written against the draft as plain
words, the only thing they read and write.
*/
type Words = Readonly<Record<string, string>>;

function draftField<Settings>(field: FormField<Words>): FormField<Settings> {
  // The form reads and writes only the field's key in its draft, a key that
  // holds words or that the settings do not name at all.
  return field as unknown as FormField<Settings>;
}

const OUTPUT = 'output:';

const SPANS: Record<NonNullable<OutputAsk['window']>, string> = {
  today: 'Today',
  week: 'This week',
  month: 'This month',
  year: 'This year',
};

/**
An output a tile can follow from one select: a number with nothing more to
pick than whose and over what span.
*/
function isFollowable(output: Output): boolean {
  return output.fields.every((field) => !field.isRequired);
}

const BY_DAY: ReadonlySet<NonNullable<OutputAsk['window']>> = new Set(['week', 'month']);

/**
The spans a field offers for an output: a field that asks day by day offers
only the week and the month.
*/
function windowsOf(output: Output, isByDay: boolean) {
  return isByDay ? output.windows.filter((window) => BY_DAY.has(window)) : output.windows;
}

/**
Whether a field offers an output at all.
*/
function isOffered(output: Output, isByDay: boolean) {
  return (
    isFollowable(output) && (!isByDay || (output.isByDay && windowsOf(output, true).length > 0))
  );
}

function isEveryones(output: Output | undefined): boolean {
  return output?.for.includes('household') ?? false;
}

function followFields<Settings>(fields: readonly SettingField<Settings>[]) {
  return fields.filter((field) => field.kind === 'follow');
}

/**
The settings as the form holds them.
*/
function toDraft<Settings extends object>(
  settings: Settings,
  fields: readonly SettingField<Settings>[],
): Settings {
  let draft = settings;
  for (const { key } of followFields(fields)) {
    const ask = parseAsk(new Map<string, unknown>(Object.entries(settings)).get(key));
    draft = {
      ...draft,
      ...(ask && { [key]: `${OUTPUT}${ask.key}` }),
      [`${key}~whose`]: ask?.personId === undefined ? '' : String(ask.personId),
      [`${key}~over`]: ask?.window ?? '',
    };
  }
  return draft;
}

/**
The settings a draft holds: an output picked is asked for whoever and over
whatever span was picked, or the first person and the week when nothing
was. An output not in the list (not read yet, or no longer offered) keeps
the ask the tile was opened with: what it follows may have gone since, and
the tile finds that out when it reads it.
*/
function fromDraft<Settings extends object>(
  draft: Settings,
  opened: Settings,
  fields: readonly SettingField<Settings>[],
  outputs: readonly Output[],
  firstPerson: number | undefined,
): Settings {
  const held = new Map<string, unknown>(Object.entries(draft));
  const was = new Map<string, unknown>(Object.entries(opened));
  const settings = new Map(held);
  for (const { key, isByDay = false } of followFields(fields)) {
    settings.delete(`${key}~whose`);
    settings.delete(`${key}~over`);
    const value = held.get(key);
    if (typeof value !== 'string' || !value.startsWith(OUTPUT)) continue;
    const output = outputs.find((each) => each.key === value.slice(OUTPUT.length));
    if (!output) {
      const stored = parseAsk(was.get(key));
      settings.set(key, stored?.key === value.slice(OUTPUT.length) ? stored : '');
      continue;
    }
    const whose = Number(held.get(`${key}~whose`) ?? '');
    const everyone = isEveryones(output) ? undefined : firstPerson;
    const personId = Number.isSafeInteger(whose) && whose > 0 ? whose : everyone;
    const windows = windowsOf(output, isByDay);
    const over = windows.find((window) => window === held.get(`${key}~over`));
    const window = over ?? (windows.includes('week') ? 'week' : windows[0]);
    const ask: OutputAsk = {
      key: output.key,
      ...(personId !== undefined && { personId }),
      ...(window !== undefined && { window }),
      ...(isByDay && { byDay: true }),
    };
    settings.set(key, ask);
  }
  // Every key of the settings is kept, and only the two draft answers are taken out.
  return Object.fromEntries(settings) as Settings;
}

/**
The fields as a form can draw them: the board's own two filled in with the
numbers the modules publish and the family as it is now.
*/
function useFormFields<Settings extends object>(
  fields: readonly SettingField<Settings>[],
  outputs: readonly Output[],
): readonly FormField<Settings>[] {
  const metrics = useFollowable();
  const { people } = useFamily();
  const { modules } = useRegistry();
  const moduleName = (id: string) => modules.find((each) => each.id === id)?.name ?? id;
  const asked: FormField<Settings>[] = [];
  for (const field of fields) {
    if (field.kind === 'follow') {
      const { kinds, offersOutputs, isShown, description, isByDay = false } = field;
      // A module's own numbers have no days, so a field that asks day by day offers none.
      const offered = isByDay
        ? []
        : metrics.filter((metric) => !kinds || kinds.includes(metric.kind));
      const linkable = offersOutputs ? outputs.filter((output) => isOffered(output, isByDay)) : [];
      // With nothing on this board to link to, the question is not asked.
      if (offered.length === 0 && linkable.length === 0) continue;
      const picked = (draft: object) => {
        const value = new Map<string, unknown>(Object.entries(draft)).get(field.key);
        return typeof value === 'string' && value.startsWith(OUTPUT)
          ? linkable.find((each) => each.key === value.slice(OUTPUT.length))
          : undefined;
      };
      asked.push(
        draftField({
          kind: 'select',
          key: field.key,
          label: field.label,
          ...(description !== undefined && { description }),
          ...(isShown && { isShown: (draft) => isShown(draft as unknown as Settings) }),
          options: [
            { value: '', label: 'Nothing: typed in below' },
            ...offered.map((metric) => ({
              value: metric.id,
              label: `${metric.group}: ${metric.name}`,
            })),
            ...linkable.map((output) => ({
              value: `${OUTPUT}${output.key}`,
              label: `${moduleName(output.module)}: ${output.label}`,
            })),
          ],
        }),
        draftField({
          kind: 'select',
          key: `${field.key}~whose`,
          label: 'Whose',
          isShown: (draft) => picked(draft) !== undefined,
          options: (draft) => [
            ...(isEveryones(picked(draft)) ? [{ value: '', label: 'Everyone' }] : []),
            ...people.map((person) => ({ value: String(person.id), label: person.name })),
          ],
        }),
        draftField({
          kind: 'select',
          key: `${field.key}~over`,
          label: 'Over',
          isShown: (draft) => {
            const output = picked(draft);
            return output !== undefined && windowsOf(output, isByDay).length > 0;
          },
          options: (draft) => {
            const output = picked(draft);
            return (output ? windowsOf(output, isByDay) : []).map((window) => ({
              value: window,
              label: SPANS[window],
            }));
          },
        }),
      );
    } else asked.push(field.kind === 'people' ? { ...field, people } : field);
  }
  return asked;
}

interface FieldSettings<Settings> {
  /**
  What a tile shows until a parent sets it, and what any field falls back
  to when what was stored for it is not right.
  */
  defaults: Settings;
  /**
  What a parent can set, in the order the panel asks.
  */
  fields: readonly SettingField<Settings>[];
}

/**
A widget's settings from a list of fields: the parser that reads them back
safely and the panel a parent changes them in, so a widget writes neither.
Spread it into `defineWidget`:

    defineWidget({
      id: 'basics.note',
      ...fieldSettings({
        defaults: { title: 'Note', words: '' },
        fields: [
          { kind: 'text', key: 'title', label: 'Title' },
          { kind: 'textarea', key: 'words', label: 'Words' },
        ],
      }),
      Component: NoteTile,
    });

`docs/widgets.md` lists the kinds of field. A setting none of them covers
(which goal) still has `parse` and `Settings` written by hand.
*/
export function fieldSettings<Settings extends object>({
  defaults,
  fields,
}: FieldSettings<Settings>): {
  parse: (raw: unknown) => Settings;
  Settings: ComponentType<SettingsProperties<Settings>>;
  fields: readonly SettingField<Settings>[];
} {
  const parse = (raw: unknown): Settings => {
    if (typeof raw !== 'object' || raw === null) return defaults;
    const stored = new Map<string, unknown>(Object.entries(raw));
    let settings = defaults;
    for (const field of fields) {
      const value = kept(field, stored.get(field.key));
      if (value !== undefined) settings = { ...settings, [field.key]: value };
    }
    return settings;
  };
  function FieldsPanel({ settings, onChange, onDraft, onCancel }: SettingsProperties<Settings>) {
    const outputs = useOutputList(
      fields.some((field) => field.kind === 'follow' && field.offersOutputs === true),
    );
    const { people } = useFamily();
    const [draft, setDraft] = useState(() => toDraft(settings, fields));
    const formFields = useFormFields(fields, outputs);
    const settled = (next: Settings) => fromDraft(next, settings, fields, outputs, people[0]?.id);
    return (
      <Form
        fields={formFields}
        value={draft}
        onChange={(next) => {
          const changed = settled(next);
          setDraft(toDraft(changed, fields));
          onDraft?.(changed);
        }}
        onSubmit={(next) => {
          onChange(settled(next));
        }}
        {...(onCancel && { onCancel })}
      />
    );
  }
  return { parse, Settings: FieldsPanel, fields };
}
