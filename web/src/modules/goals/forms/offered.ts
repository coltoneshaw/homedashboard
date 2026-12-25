import type { FormField } from '@/shared/ds';
import type { GoalChoice, GoalPicked, GoalType, GoalTypeField } from '@/lib/wire';

/**
What a parent has picked for the fields of an offered type, held in the goal draft beside its other
answers. The prefix says the kind of the field, so each key holds one kind of value: one of a
list is a string, several are a list, a switch is on or off.
*/
export interface OfferedPicks {
  [one: `one:${string}`]: string;
  [many: `many:${string}`]: readonly string[];
  [on: `on:${string}`]: boolean;
}

/**
Whether a type is a module's offer rather than one the app has built in.
*/
export function isOffered(type: GoalType | undefined): type is GoalType {
  return type?.module !== undefined && type.module !== '';
}

/**
The types in the order the form lists them: the built-in ones, where goals are logged by hand,
first, then the offers, each group as the server sent it.
*/
export function typesInOrder(types: readonly GoalType[]): GoalType[] {
  return [...types.filter((type) => !isOffered(type)), ...types.filter(isOffered)];
}

export function draftKeyOf(field: GoalTypeField): keyof OfferedPicks {
  if (field.kind === 'many') return `many:${field.key}`;
  if (field.kind === 'switch') return `on:${field.key}`;
  return `one:${field.key}`;
}

function emptyAnswer(field: GoalTypeField): readonly string[] | boolean | string {
  if (field.kind === 'many') return [];
  return field.kind === 'switch' ? false : '';
}

/**
Brings the draft's picks to the fields of the type now chosen: a pick for a field the type has
is kept, one for another type is dropped, and a field not yet answered starts empty.
*/
export function settlePicks<Draft extends object>(draft: Draft, type: GoalType | undefined): Draft {
  const held = draft as Record<string, unknown>;
  const kept = Object.fromEntries(
    Object.entries(held).filter(([key]) => !/^(one|many|on):/.test(key)),
  );
  const fields = isOffered(type) ? (type.fields ?? []) : [];
  const answers = Object.fromEntries(
    fields.map((field) => {
      const key = draftKeyOf(field);
      return [key, held[key] ?? emptyAnswer(field)];
    }),
  );
  return { ...kept, ...answers } as Draft;
}

function labelOf(choice: GoalChoice): string {
  return choice.group === '' ? choice.label : `${choice.group}: ${choice.label}`;
}

/**
The Form fields of an offered type: one for each field it asks, a list to pick one of, a list to
pick several of, or a switch. A list that is empty says so and how to fix it, in the words the
module gave the field.
*/
export function offeredFields<Draft extends OfferedPicks>(
  type: GoalType | undefined,
  choices: Record<string, readonly GoalChoice[] | 'failed'>,
): FormField<Draft>[] {
  const fields = isOffered(type) ? (type.fields ?? []) : [];
  return fields.map((field): FormField<OfferedPicks> => {
    const answer = choices[field.key];
    // A list not back yet, or that could not be read, is said so: never the words for an empty one.
    if (field.kind !== 'switch' && (answer === undefined || answer === 'failed')) {
      return {
        kind: 'figure',
        key: `list:${field.key}`,
        label: field.label,
        value: () => (answer === 'failed' ? 'Could not load' : 'Loading'),
      };
    }
    const list: readonly GoalChoice[] = typeof answer === 'object' ? answer : [];
    // The module's own words stay; a list of one with nothing in it says so (the several-of part says it itself).
    const description =
      field.kind === 'one' && list.length === 0
        ? [field.help, 'Nothing to pick yet.'].filter((words) => words !== '').join(' ')
        : field.help;
    const base = {
      label: field.label,
      ...(description !== '' && { description }),
    };
    if (field.kind === 'switch') {
      return { ...base, kind: 'switch', key: `on:${field.key}` };
    }
    if (field.kind === 'many') {
      return {
        ...base,
        kind: 'choices',
        key: `many:${field.key}`,
        options: list.map((choice) => ({
          value: choice.value,
          label: choice.label,
          ...(choice.group !== '' && { group: choice.group }),
        })),
      };
    }
    const options = list.map((choice) => ({ value: choice.value, label: labelOf(choice) }));
    return {
      ...base,
      kind: 'select',
      key: `one:${field.key}`,
      options: [{ value: '', label: 'Pick one' }, ...options],
      isDisabled: list.length === 0,
    };
  }) as unknown as FormField<Draft>[];
}

/**
What the draft's picks say to the server: for each field the type asks, the values picked. A field
left empty says nothing, a switch says "true" or "false".
*/
export function pickedOf(draft: OfferedPicks, type: GoalType | undefined): GoalPicked | undefined {
  if (!isOffered(type)) return undefined;
  const picked: GoalPicked = {};
  const fields = type.fields ?? [];
  for (const field of fields) {
    const held = draft[draftKeyOf(field)];
    if (field.kind === 'switch') picked[field.key] = [held === true ? 'true' : 'false'];
    else if (Array.isArray(held) && held.length > 0 && field.kind === 'many')
      picked[field.key] = held.map(String);
    else if (held !== '' && typeof held === 'string' && field.kind === 'one')
      picked[field.key] = [held];
  }
  return picked;
}

/**
What the draft's picks say once every required field of the type has an answer, and nothing before:
the pick that is worth asking the module about.
*/
export function wholePick(draft: OfferedPicks, type: GoalType | undefined): GoalPicked | undefined {
  const picked = pickedOf(draft, type);
  if (!picked || !isOffered(type)) return undefined;
  const fields = type.fields ?? [];
  return fields.every((field) => !field.isRequired || picked[field.key] !== undefined)
    ? picked
    : undefined;
}
