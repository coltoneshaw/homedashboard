import { useState } from 'react';
import { Form } from '@/shared/ds';
import type { FormField } from '@/shared/ds';
import { useModuleSettings, useSaveModuleSettings } from './useModuleSettings';

type KeysOf<Values, Value> = {
  [Key in keyof Values]-?: Values[Key] extends Value ? Key : never;
}[keyof Values] &
  string;

/**
A number kept whole, in tenths or whatever `scale` says, and typed as the
person reads it: a bar of 45 lb is kept as 450. Kept 0 is nothing typed,
which `zeroLabel` names. A number out of range is brought to the least or
the most, as the server reads it.
*/
interface AmountSetting<Settings> extends Asked<Settings> {
  kind: 'amount';
  key: KeysOf<Settings, number>;
  /**
  The least and the most, as the person reads them.
  */
  min: number;
  max: number;
  step?: number;
  /**
  How many kept units make one the person reads. Default 1.
  */
  scale?: number;
  unit?: string;
  zeroLabel?: string;
  /**
  What 0 stands for, shown as a number with a way back to it: 45 for a barbell in pounds.
  */
  normal?: number;
}

interface Asked<Settings> {
  /**
  Asks this only when it applies. Left out, it is always asked.
  */
  isShown?: (settings: Settings) => boolean;
  label: string;
  description?: string;
}

interface TextSetting<Settings> extends Asked<Settings> {
  kind: 'text';
  key: KeysOf<Settings, string>;
}

interface SelectSetting<Settings> extends Asked<Settings> {
  kind: 'select';
  key: KeysOf<Settings, string>;
  options: readonly (string | { value: string; label: string })[];
}

interface SwitchSetting<Settings> extends Asked<Settings> {
  kind: 'switch';
  key: KeysOf<Settings, boolean>;
}

interface NumberSetting<Settings> extends Asked<Settings> {
  kind: 'number';
  key: KeysOf<Settings, number>;
  min: number;
  max: number;
}

/**
One thing a parent can set for a module in Admin: what a form asks, drawn
by the Form of the design system.
*/
export type ModuleSettingField<Settings> =
  | TextSetting<Settings>
  | SelectSetting<Settings>
  | SwitchSetting<Settings>
  | NumberSetting<Settings>
  | AmountSetting<Settings>;

interface ModuleSettingsSpec<Settings> {
  /**
  What a module has until a parent sets it. The server keeps its own copy in
  the module's Go settings: name that struct beside these, and keep the two
  equal.
  */
  defaults: Settings;
  /**
  What a parent can set, in the order the form asks.
  */
  fields: readonly ModuleSettingField<Settings>[];
}

function scaleOf<Settings>(field: AmountSetting<Settings>) {
  return field.scale ?? 1;
}

/**
One stored value as its field allows it, or undefined when it is not one:
the wrong type, out of range, or not among the choices.
*/
function kept<Settings>(field: ModuleSettingField<Settings>, value: unknown) {
  switch (field.kind) {
    case 'text': {
      return typeof value === 'string' ? value : undefined;
    }
    case 'select': {
      const isOffered = field.options.some(
        (option) => (typeof option === 'string' ? option : option.value) === value,
      );
      return typeof value === 'string' && isOffered ? value : undefined;
    }
    case 'switch': {
      return typeof value === 'boolean' ? value : undefined;
    }
    case 'number': {
      const isInRange =
        typeof value === 'number' &&
        Number.isSafeInteger(value) &&
        value >= field.min &&
        value <= field.max;
      return isInRange ? value : undefined;
    }
    case 'amount': {
      if (typeof value !== 'number' || !Number.isSafeInteger(value)) return undefined;
      if (value === 0) return 0;
      const scale = scaleOf(field);
      return Math.min(Math.max(value, field.min * scale), field.max * scale);
    }
  }
}

/**
A module's settings from a list of fields: the parser that reads them back
safely, the hooks that read and save them, and the form Admin draws, so a
module writes none of them:

    export const fitnessSettings = moduleSettings('fitness', {
      // The Go copy: internal/fitness/settings.go, Settings.
      defaults: { weightUnit: 'lb', barTenth: 0 },
      fields: [{ kind: 'select', key: 'weightUnit', label: 'Weight unit', options: units }],
    });

Each value is saved with the JSON type the module's Go settings have: a
number as a number. Where the two disagree, the server reads every field as
its default.
*/
export function moduleSettings<Settings extends object>(
  moduleId: string,
  { defaults, fields }: ModuleSettingsSpec<Settings>,
) {
  // The form holds an amount as typed text and everything else as kept.
  type Draft = Record<string, unknown>;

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

  const draftOf = (settings: Settings): Draft => {
    const draft: Draft = Object.fromEntries(Object.entries(settings));
    for (const field of fields) {
      if (field.kind !== 'amount') continue;
      const value = draft[field.key];
      draft[field.key] = value === 0 ? '' : String(value);
    }
    return draft;
  };

  // Only the keys the form asks: the server keeps the rest as they are.
  const sentOf = (draft: Draft): Partial<Settings> => {
    let sent: Partial<Settings> = {};
    for (const field of fields) {
      const value = draft[field.key];
      const saved = field.kind === 'amount' ? (value === '' ? 0 : Number(value)) : value;
      sent = { ...sent, [field.key]: saved };
    }
    return sent;
  };

  // The form holds an amount as text, so its draft is not the settings type.
  const formFields = fields.map((field) => {
    const { isShown } = field;
    return isShown
      ? { ...field, isShown: (draft: Draft) => isShown({ ...defaults, ...sentOf(draft) }) }
      : field;
  }) as unknown as readonly FormField<Draft>[];

  const useSettings = (): Settings => useModuleSettings(moduleId, parse);
  const useSave = () => useSaveModuleSettings<Partial<Settings>>(moduleId);

  function SettingsDraft({ saved }: { saved: Settings }) {
    const save = useSave();
    const [draft, setDraft] = useState(() => draftOf(saved));
    return (
      <Form
        fields={formFields}
        value={draft}
        onChange={setDraft}
        error={save.error?.message}
        isBusy={save.isPending}
        onSubmit={(done) => {
          if (save.isPending) return;
          save.mutate(sentOf(done));
        }}
      />
    );
  }

  /**
  The module's settings as a form: what is saved, and Save.
  */
  function SettingsForm() {
    const saved = useSettings();
    // Starts again from what is saved when that changes, such as when it first arrives.
    return <SettingsDraft key={JSON.stringify(saved)} saved={saved} />;
  }

  return { parse, fields, useSettings, useSave, SettingsForm };
}
