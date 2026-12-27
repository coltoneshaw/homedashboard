import type { OutputAsk, ShowWhen } from '@/lib/wire';

/**
What a parent has picked so far: a number, whose, over what span, and the
test. `key` is empty while the tile shows whatever the number says.
*/
export interface ShowWhenDraft {
  key: string;
  personId?: number;
  window?: NonNullable<OutputAsk['window']>;
  test: ShowWhen['test'];
  /**
  The amount for over and under, in the number's own unit.
  */
  value?: number;
}

/**
The draft a saved show-when opens as.
*/
export function draftOf(showWhen: ShowWhen | undefined): ShowWhenDraft {
  if (!showWhen) return { key: '', test: 'any' };
  const { ask, test, valueMilli } = showWhen;
  return {
    key: ask.key,
    ...(ask.personId !== undefined && { personId: ask.personId }),
    ...(ask.window !== undefined && { window: ask.window }),
    test,
    ...(valueMilli !== undefined && { value: valueMilli / 1000 }),
  };
}

/**
Whether the test needs an amount.
*/
export function isAmountTest(test: ShowWhen['test']): boolean {
  return test === 'over' || test === 'under';
}

/**
The ask a draft reads: its number, whose and over what span.
*/
export function askOf(draft: ShowWhenDraft): OutputAsk {
  return {
    key: draft.key,
    ...(draft.personId !== undefined && { personId: draft.personId }),
    ...(draft.window !== undefined && { window: draft.window }),
  };
}

/**
The show-when a draft saves, with what the board does while it is off, or
nothing when no number is picked or an amount is missing.
*/
export function showWhenOf(
  draft: ShowWhenDraft,
  whileOff: Pick<ShowWhen, 'whileOff' | 'replaceWith'>,
): ShowWhen | undefined {
  if (draft.key === '') return undefined;
  if (isAmountTest(draft.test) && draft.value === undefined) return undefined;
  return {
    ask: askOf(draft),
    test: draft.test,
    ...(isAmountTest(draft.test) &&
      draft.value !== undefined && { valueMilli: Math.round(draft.value * 1000) }),
    ...whileOff,
  };
}
