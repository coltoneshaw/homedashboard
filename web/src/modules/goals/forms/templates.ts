import { addDays } from '@/lib/dates';
import type { GoalType, GoalTypeField } from '@/lib/wire';
import type { defineGoalTemplate } from '@/shared/board';
import { pickKeyOf, settlePicks } from '@/shared/board';
import { fieldsOf } from './offered';
import type { GoalDraft } from './goalDraft';
import { settle } from './newGoal';

/**
A ready-made goal as a module declares it (`defineGoalTemplate`).
*/
export type GoalTemplate = ReturnType<typeof defineGoalTemplate>;

/**
The ready-made goals a new goal may start from: the ones whose type the server offers this reader,
so a template for a goal only parents may see is never shown to anyone else.
*/
export function templatesFor(
  templates: readonly GoalTemplate[],
  types: readonly GoalType[],
): readonly GoalTemplate[] {
  return templates.filter((template) => types.some((type) => type.key === template.type));
}

function answerOf(
  field: GoalTypeField,
  given: readonly string[],
): string | boolean | readonly string[] {
  if (field.kind === 'many') return given;
  return field.kind === 'switch' ? given[0] === 'true' : (given[0] ?? '');
}

/**
The form as a template starts it: its type and what it fills in, which the parent may still change.
A template knows no dates, so a day count is counted from today. A blank template leaves the rest
of the form as it is.
*/
export function startedFrom(
  draft: GoalDraft,
  template: GoalTemplate | undefined,
  types: readonly GoalType[],
  today: string,
): GoalDraft {
  if (!template) return { ...draft, template: '' };
  const type = types.find((each) => each.key === template.type);
  const { form } = template;
  const answers: Record<string, string | boolean | readonly string[]> = {};
  const fields = fieldsOf(type) ?? [];
  for (const field of fields) {
    const given = form.picked?.[field.key];
    if (given !== undefined) answers[pickKeyOf(field)] = answerOf(field, given);
  }
  const started = {
    ...draft,
    ...answers,
    template: template.id,
    kind: template.type,
    ...(form.title !== undefined && { title: form.title }),
    ...(form.frame !== undefined && { frame: form.frame }),
    ...(form.period !== undefined && { period: form.period }),
    ...(form.rhythm !== undefined && { pace: form.rhythm }),
    ...(form.targetMilli !== undefined && { target: String(form.targetMilli / 1000) }),
    ...(form.dueInDays !== undefined && { due: addDays(today, form.dueInDays) }),
  };
  return settlePicks(settle(started, types), fieldsOf(type));
}
