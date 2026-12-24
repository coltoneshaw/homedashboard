import { useState } from 'react';
import type { ComponentType } from 'react';
import { Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import type { Metric } from './metric';
import { useFamily } from './useFamily';
import { useFollowable } from './useFollowed';
import type { SettingsProperties } from './widget';

type KeysOf<Values, Value> = {
  [Key in keyof Values]-?: Values[Key] extends Value ? Key : never;
}[keyof Values] &
  string;

/**
Links the tile to a number another module keeps: a budget category, a
savings pot. The setting holds that number's id, or '' when the tile is
kept by hand. The tile reads it with `useFollowed`.
*/
interface FollowField<Settings> {
  /**
  Asks this only when it applies. Left out, it is always asked.
  */
  isShown?: (settings: Settings) => boolean;
  kind: 'follow';
  key: KeysOf<Settings, string>;
  label: string;
  description?: string;
  /**
  Offer only numbers of these kinds, in the publishing module's words
  ('limit'). Left out, every number there is.
  */
  kinds?: readonly Metric['kind'][];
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
      return typeof value === 'string' ? value : undefined;
    }
    case 'people': {
      return Array.isArray(value)
        ? value.filter((each): each is number => Number.isSafeInteger(each))
        : undefined;
    }
  }
}

/**
The fields as a form can draw them: the board's own two filled in with the
numbers the modules publish and the family as it is now.
*/
function useFormFields<Settings>(
  fields: readonly SettingField<Settings>[],
): readonly FormField<Settings>[] {
  const metrics = useFollowable();
  const { people } = useFamily();
  const asked: FormField<Settings>[] = [];
  for (const field of fields) {
    if (field.kind === 'follow') {
      const { kinds, ...rest } = field;
      const offered = metrics.filter((metric) => !kinds || kinds.includes(metric.kind));
      // With nothing on this board to link to, the question is not asked.
      if (offered.length > 0)
        asked.push({
          ...rest,
          kind: 'select',
          options: [
            { value: '', label: 'Nothing: typed in below' },
            ...offered.map((metric) => ({
              value: metric.id,
              label: `${metric.group}: ${metric.name}`,
            })),
          ],
        });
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
    const [draft, setDraft] = useState(settings);
    const formFields = useFormFields(fields);
    return (
      <Form
        fields={formFields}
        value={draft}
        onChange={(next) => {
          setDraft(next);
          onDraft?.(next);
        }}
        onSubmit={onChange}
        {...(onCancel && { onCancel })}
      />
    );
  }
  return { parse, Settings: FieldsPanel, fields };
}
