import type {
  ChoiceOption,
  FormField,
  GroupRow,
  GroupSpec,
  PeopleField,
  SetRow,
  SetsField,
} from './formFields';

/**
What a many-choice field holds that is still offered: a value no longer among
its options is not counted and is dropped on the next change.
*/
export function offeredOf(options: readonly ChoiceOption[], value: unknown): readonly string[] {
  const held = Array.isArray(value) ? value : [];
  return options.map((option) => option.value).filter((offered) => held.includes(offered));
}

/**
The options in the order they are drawn: those with no group first, then each
group in the order its first option was given.
*/
export function groupsOf(options: readonly ChoiceOption[]) {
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

export function isNeeded<Values>(field: PeopleField<Values>, draft: Values): boolean {
  return typeof field.isRequired === 'function'
    ? field.isRequired(draft)
    : field.isRequired === true;
}

export function problemWith<Values>(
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
    case 'repeat':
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
export function rowsOf(value: unknown): GroupRow[] {
  const held: unknown[] = Array.isArray(value) ? value : [];
  return held.filter((row): row is GroupRow => typeof row === 'object' && row !== null);
}

/**
The sets a nested list holds: a draft that is not a list of rows has none.
*/
export function setRowsOf(value: unknown): SetRow[] {
  const held: unknown[] = Array.isArray(value) ? value : [];
  return held.filter((row): row is SetRow => typeof row === 'object' && row !== null);
}

/**
A field of a set as an ordinary field: its `isShown` is read first, by the caller, with the row.
*/
export function inSetOf(each: SetsField<GroupRow>['fields'][number]): FormField<SetRow> {
  return each as unknown as FormField<SetRow>;
}

/**
A sets field without the row it sits in, once its row is no longer a type parameter.
*/
export function setsOf(field: { kind: 'sets' }): SetsField<GroupRow> {
  return field as unknown as SetsField<GroupRow>;
}

/**
A group's own words and fields, without the draft it sits in. The form holds
every kind of draft at once, so this is the one place a group's row is read as
plain words.
*/
export function specOf(field: { kind: 'group' }): GroupSpec {
  return field as unknown as GroupSpec;
}

/**
The fields of a group that apply to one row.
*/
export function askedOf(spec: GroupSpec, row: GroupRow): readonly FormField<GroupRow>[] {
  return spec.fields.filter((each) => each.isShown?.(row) ?? true);
}

/**
The fields a group's row draws in its grid: all it asks but its sets, which go under.
*/
export function fieldsOf(spec: GroupSpec, row: GroupRow): readonly FormField<GroupRow>[] {
  return askedOf(spec, row).filter((each) => each.kind !== 'sets');
}

/**
How many of a group's row's fields are numbers: two or more share a row of their own.
*/
export function numbersOf(spec: GroupSpec, row: GroupRow): number {
  return fieldsOf(spec, row).filter((each) => each.kind === 'amount').length;
}

/**
A name typed into an open-ended choice, trimmed and, when it matches an option apart from its
case, that option.
*/
export function settledName(typed: string, names: readonly string[]): string {
  const name = typed.trim();
  return names.find((each) => each.toLowerCase() === name.toLowerCase()) ?? name;
}

/**
The values as they are sent: an open-ended choice settled, in the form, in a group's rows and in
a row's sets.
*/
export function settledOf<Values>(fields: readonly FormField<Values>[], values: Values): Values {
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
Whole seconds as minutes and seconds: 541 is "9:01".
*/
export function clockOfSeconds(seconds: number): string {
  const minutes = Math.floor(seconds / 60) % 60;
  const hours = Math.floor(seconds / 3600);
  const rest = String(seconds % 60).padStart(2, '0');
  return hours > 0
    ? `${String(hours)}:${String(minutes).padStart(2, '0')}:${rest}`
    : `${String(minutes)}:${rest}`;
}
