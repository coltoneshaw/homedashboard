import type { PickFields } from '@/shared/board';
import type { GoalType } from '@/lib/wire';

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

/**
The fields a type offers to be picked: none asked of a built-in type.
*/
export function fieldsOf(type: GoalType | undefined): PickFields {
  return isOffered(type) ? (type.fields ?? []) : undefined;
}
