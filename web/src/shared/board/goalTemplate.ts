import type { TileSize } from '@/shared/ds';
import type { Module } from './module';

/**
A ready-made goal: a kind of goal, a form already filled in, and the board
the new goal starts with.
*/
export interface GoalTemplate {
  /**
  "module.name": "workout.marathon".
  */
  id: string;
  name: string;
  blurb: string;
  /**
  The goal type it makes: one of this module's offers, or a built-in type.
  */
  type: string;
  /**
  What the new-goal form starts with. The parent may change any of it.
  */
  form: GoalPrefill;
  /**
  The goal's own board as it starts: any module's widgets, by id.
  */
  board: readonly TemplateTile[];
}

/**
One tile of a template's board. The goal it is about is the board's subject.
*/
export interface TemplateTile {
  widget: string;
  size: TileSize;
  settings?: unknown;
}

/**
The form's starting answers. Days are counted from the day the goal is made,
because a template knows no dates.
*/
export interface GoalPrefill {
  title?: string;
  frame?: string;
  period?: string;
  rhythm?: string;
  targetMilli?: number;
  dueInDays?: number;
  isCatchUpOn?: boolean;
  /**
  Answers to the offer's own fields, by field key.
  */
  picked?: Readonly<Record<string, readonly string[]>>;
}

/**
Declares a ready-made goal. The shape is checked here so a manifest reads as
plain data.
*/
export function defineGoalTemplate(template: GoalTemplate): GoalTemplate {
  return template;
}

/**
What is wrong with the goal offers and templates in a list of modules, one
sentence each; none when they are all as they should be. A module's offers
and templates carry its id, a template makes a goal of its own module's
offers or of a built-in type, and its board names only widgets some module in
the list brings, at a size that widget allows.
*/
export function templateProblems(modules: readonly Module[]): readonly string[] {
  const widgets = new Map(
    modules.flatMap((module) => module.widgets ?? []).map((widget) => [widget.id, widget]),
  );
  const problems: string[] = [];
  for (const module of modules) {
    const own = `${module.id}.`;
    const offers = module.goalOffers ?? [];
    const templates = module.goalTemplates ?? [];
    for (const offer of offers) {
      if (!offer.type.startsWith(own)) {
        problems.push(
          `The goal offer "${offer.type}" is not named after its module "${module.id}"`,
        );
      }
    }
    for (const template of templates) {
      if (!template.id.startsWith(own)) {
        problems.push(
          `The goal template "${template.id}" is not named after its module "${module.id}"`,
        );
      }
      // A built-in type has no dot, so the rule needs no list of them.
      if (template.type.includes('.') && !template.type.startsWith(own)) {
        problems.push(
          `The goal template "${template.id}" makes "${template.type}", which is not an offer of its module "${module.id}"`,
        );
      }
      for (const tile of template.board) {
        const widget = widgets.get(tile.widget);
        if (!widget) {
          problems.push(
            `The goal template "${template.id}" has a tile for "${tile.widget}", which no module brings`,
          );
        } else if (!widget.sizes.includes(tile.size)) {
          problems.push(
            `The goal template "${template.id}" has "${tile.widget}" at ${tile.size}, which it does not allow`,
          );
        }
      }
    }
  }
  return problems;
}
