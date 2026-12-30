import { useState } from 'react';
import type { ComponentType } from 'react';
import { Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { GoalUnit, ListSummary, Output, OutputAsk, OutputField } from '@/lib/wire';
import { parseAsk } from './followAsk';
import { SPAN_LABELS } from './spanLabels';
import { useFamily } from './useFamily';
import { useListChoices } from './useListChoices';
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
  Offer only numbers in these units ('percent'). Left out, every unit.
  */
  units?: readonly GoalUnit['kind'][];
  /**
  Offer only the picks the module tags so ('limit'). Left out, every pick.
  */
  tags?: readonly string[];
  /**
  Offer only outputs that answer day by day, over this week or this month, and
  ask for their days.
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
Shows one of the lists the household keeps (`/lists`). The setting holds the
list's id, or 0 when none is picked; the tile reads the list itself.
*/
interface ListField<Settings> {
  /**
  Asks this only when it applies. Left out, it is always asked.
  */
  isShown?: (settings: Settings) => boolean;
  kind: 'list';
  key: KeysOf<Settings, number>;
  label: string;
  description?: string;
}

/**
One thing a parent can set on a tile: any field a form has, or one of the
two only a board can fill in, because it knows the family and what every
module publishes.
*/
type SettingField<Settings> =
  | Exclude<
      FormField<Settings>,
      {
        kind: 'people' | 'choices' | 'group' | 'amount' | 'duration' | 'figure' | 'sets' | 'repeat';
      }
    >
  | FollowField<Settings>
  | FamilyField<Settings>
  | ListField<Settings>;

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
    // A list put away since stays picked; the tile finds that out when it reads it.
    case 'list': {
      return typeof value === 'number' && Number.isSafeInteger(value) && value >= 0
        ? value
        : undefined;
    }
    case 'people': {
      return Array.isArray(value)
        ? value.filter((each): each is number => Number.isSafeInteger(each))
        : undefined;
    }
  }
}

/**
What an object keeps under a key it may not name.
*/
function storedAt(kept: object, key: string): unknown {
  return new Map<string, unknown>(Object.entries(kept)).get(key);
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

/**
The one thing a tile picks in an output to follow it, when it asks one: a
budget category in a share. An output that asks more is not offered.
*/
function pickOf(output: Output): OutputField | undefined {
  return output.fields.find((field) => field.isRequired);
}

/**
An output a tile can follow from one select: a number with nothing more to
pick than whose and over what span, or one thing of one list, offered as a
choice of its own.
*/
function isFollowable(output: Output): boolean {
  const required = output.fields.filter((field) => field.isRequired);
  return required.length === 0 || (required.length === 1 && required[0]?.kind === 'one');
}

/**
What the select holds for an output, and the one thing picked in it.
*/
function optionOf(key: string, pick?: { field: string; value: string }): string {
  return pick ? `${OUTPUT}${key}|${pick.field}=${pick.value}` : `${OUTPUT}${key}`;
}

/**
The output and the one thing picked that the select holds, or nothing when it
holds no output.
*/
function readOption(
  value: unknown,
): { key: string; pick?: { field: string; value: string } } | undefined {
  if (typeof value !== 'string' || !value.startsWith(OUTPUT)) return;
  const [key = '', picked] = value.slice(OUTPUT.length).split('|', 2);
  if (picked === undefined) return { key };
  const at = picked.indexOf('=');
  return { key, pick: { field: picked.slice(0, at), value: picked.slice(at + 1) } };
}

/**
What the select holds for a tile's ask.
*/
function optionOfAsk(ask: OutputAsk): string {
  const [field, values] = Object.entries(ask.picked ?? {})[0] ?? [];
  const value = values?.[0];
  return optionOf(
    ask.key,
    field === undefined || value === undefined ? undefined : { field, value },
  );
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
Whether a field offers an output: one that asks day by day offers only an
output with days, over the week or the month.
*/
function isOffered(output: Output, isByDay: boolean) {
  return !isByDay || (output.isByDay && windowsOf(output, true).length > 0);
}

function isEveryones(output: Output | undefined): boolean {
  return output?.for.includes('household') ?? false;
}

/**
The people of the family an output may be read for, in the family's order:
only those the server names, and nobody for a number that is the household's.
*/
function whoseOf<Person extends { id: number }>(
  output: Output | undefined,
  people: readonly Person[],
): readonly Person[] {
  const named = output?.for.includes('people') === true ? (output.personIds ?? []) : [];
  return people.filter((person) => named.includes(person.id));
}

/**
Whether a tile can be linked to an output: it asks nothing more than whose
and when, and it can be read for the household or for someone.
*/
function isLinkable(output: Output, people: readonly { id: number }[]): boolean {
  return isFollowable(output) && (isEveryones(output) || whoseOf(output, people).length > 0);
}

function followFields<Settings>(fields: readonly SettingField<Settings>[]) {
  return fields.filter((field) => field.kind === 'follow');
}

/**
The list fields among the fields: a select holds their id as a string.
*/
function listFields<Settings>(fields: readonly SettingField<Settings>[]) {
  return fields.filter((field) => field.kind === 'list');
}

/**
The settings as the form holds them.
*/
function toDraft<Settings extends object>(
  settings: Settings,
  fields: readonly SettingField<Settings>[],
): Settings {
  let draft = settings;
  for (const { key } of listFields(fields)) {
    const id = storedAt(settings, key);
    draft = { ...draft, [key]: typeof id === 'number' && id > 0 ? String(id) : '' };
  }
  for (const { key } of followFields(fields)) {
    const ask = parseAsk(storedAt(settings, key));
    draft = {
      ...draft,
      ...(ask && { [key]: optionOfAsk(ask) }),
      [`${key}~whose`]: ask?.personId === undefined ? '' : String(ask.personId),
      [`${key}~over`]: ask?.window ?? '',
    };
  }
  return draft;
}

/**
The settings a draft holds: an output picked is asked for whoever and over
whatever span was picked, or the first person and the week when nothing
was. Only someone the output may be read for is kept. An output not in the list (not read yet, or no longer offered) keeps
the ask the tile was opened with: what it follows may have gone since, and
the tile finds that out when it reads it.
*/
function fromDraft<Settings extends object>(
  draft: Settings,
  opened: Settings,
  fields: readonly SettingField<Settings>[],
  outputs: readonly Output[],
  people: readonly { id: number }[],
): Settings {
  const held = new Map<string, unknown>(Object.entries(draft));
  const was = new Map<string, unknown>(Object.entries(opened));
  const settings = new Map(held);
  for (const { key } of listFields(fields)) {
    settings.set(key, Number(held.get(key) ?? 0) || 0);
  }
  for (const { key, isByDay = false } of followFields(fields)) {
    settings.delete(`${key}~whose`);
    settings.delete(`${key}~over`);
    const option = readOption(held.get(key));
    if (!option) continue;
    const output = outputs.find((each) => each.key === option.key);
    if (!output) {
      const stored = parseAsk(was.get(key));
      settings.set(key, stored && optionOfAsk(stored) === held.get(key) ? stored : '');
      continue;
    }
    const readable = whoseOf(output, people).map((person) => person.id);
    const whose = Number(held.get(`${key}~whose`) ?? '');
    const everyone = isEveryones(output) ? undefined : readable[0];
    const personId = readable.includes(whose) ? whose : everyone;
    const windows = windowsOf(output, isByDay);
    const over = windows.find((window) => window === held.get(`${key}~over`));
    const window = over ?? (windows.includes('week') ? 'week' : windows[0]);
    const ask: OutputAsk = {
      key: output.key,
      ...(option.pick && { picked: { [option.pick.field]: [option.pick.value] } }),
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
  lists: readonly ListSummary[],
): readonly FormField<Settings>[] {
  const { people } = useFamily();
  const { modules } = useRegistry();
  const moduleName = (id: string) => modules.find((each) => each.id === id)?.name ?? id;
  const asked: FormField<Settings>[] = [];
  for (const field of fields) {
    if (field.kind === 'follow') {
      const { units, tags, isShown, description, isByDay = false } = field;
      const linkable = outputs.filter(
        (output) =>
          isLinkable(output, people) &&
          isOffered(output, isByDay) &&
          (!units || units.includes(output.unit.kind)),
      );
      const options = linkable.flatMap((output) => {
        const pick = pickOf(output);
        if (!pick && tags) {
          return [];
        }
        const module = moduleName(output.module);
        if (!pick) {
          return { value: optionOf(output.key), label: `${module}: ${output.label}` };
        }
        return pick.choices
          .filter((choice) => !tags || (choice.tag !== undefined && tags.includes(choice.tag)))
          .map((choice) => ({
            value: optionOf(output.key, { field: pick.key, value: choice.value }),
            label: `${module}: ${choice.label}`,
          }));
      });
      // With nothing on this board to link to, the question is not asked.
      if (options.length === 0) continue;
      const picked = (draft: object) => {
        const option = readOption(storedAt(draft, field.key));
        return linkable.find((each) => each.key === option?.key);
      };
      asked.push(
        draftField({
          kind: 'select',
          key: field.key,
          label: field.label,
          ...(description !== undefined && { description }),
          ...(isShown && { isShown: (draft) => isShown(draft as unknown as Settings) }),
          options: [{ value: '', label: 'Nothing: typed in below' }, ...options],
        }),
        draftField({
          kind: 'select',
          key: `${field.key}~whose`,
          label: 'Whose',
          // A number that is the household's only is nobody's, so the question is not asked.
          isShown: (draft) => whoseOf(picked(draft), people).length > 0,
          options: (draft) => [
            ...(isEveryones(picked(draft)) ? [{ value: '', label: 'Everyone' }] : []),
            ...whoseOf(picked(draft), people).map((person) => ({
              value: String(person.id),
              label: person.name,
            })),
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
              label: SPAN_LABELS[window],
            }));
          },
        }),
      );
    } else if (field.kind === 'list') {
      const { isShown, description } = field;
      asked.push(
        draftField({
          kind: 'select',
          key: field.key,
          label: field.label,
          ...(description !== undefined && { description }),
          ...(isShown && { isShown: (draft) => isShown(draft as unknown as Settings) }),
          options: lists.map((list) => ({ value: String(list.id), label: list.name })),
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
    const outputs = useOutputList(fields.some((field) => field.kind === 'follow'));
    const { people } = useFamily();
    const [draft, setDraft] = useState(() => toDraft(settings, fields));
    const lists = useListChoices(fields.some((field) => field.kind === 'list'));
    const formFields = useFormFields(fields, outputs, lists);
    const settled = (next: Settings) => fromDraft(next, settings, fields, outputs, people);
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
