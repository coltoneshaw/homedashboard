import { useState } from 'react';
import type { GoalContainer } from '@/lib/wire';
import { useChangeGoalContainer, wholeContainer } from './useChangeGoalContainer';
import { useMakeGoalContainer } from './useMakeGoalContainer';

/**
The year as the form holds it: the year's container and the parts of life under it.
*/
export interface YearWords {
  word: string;
  statement: string;
  question: string;
  pillars: readonly string[];
}

/**
Saves the year: the top container (word, statement, question) and each pillar under it.
What is there is changed and what is missing is made, one write after another; a
refusal stops at the first and says why.
*/
export function useSaveYear(year: GoalContainer | undefined, pillars: readonly GoalContainer[]) {
  const make = useMakeGoalContainer();
  const change = useChangeGoalContainer();
  const [error, setError] = useState<Error>();
  const [isSaving, setIsSaving] = useState(false);
  const [isSaved, setIsSaved] = useState(false);

  const send = async (words: YearWords) => {
    setError(undefined);
    setIsSaved(false);
    setIsSaving(true);
    try {
      const top = {
        name: words.word.trim(),
        note: words.statement.trim(),
        question: words.question.trim(),
      };
      let id = year?.id ?? 0;
      if (year) {
        await change.mutateAsync({ id: year.id, change: wholeContainer(year, top) });
      } else {
        const made = await make.mutateAsync(top);
        id = made.id;
      }
      for (const [place, name] of words.pillars.entries()) {
        const existing = pillars[place];
        if (existing) {
          if (existing.name !== name.trim()) {
            await change.mutateAsync({
              id: existing.id,
              change: wholeContainer(existing, { name: name.trim() }),
            });
          }
        } else {
          await make.mutateAsync({ parentId: id, name: name.trim(), sortOrder: place });
        }
      }
      setIsSaved(true);
    } catch (error_) {
      setError(error_ instanceof Error ? error_ : new Error('That did not save'));
    } finally {
      setIsSaving(false);
    }
  };
  return {
    send,
    error,
    isSaving,
    isSaved,
    /**
    Forgets that it saved, once the words are changed again.
    */
    forget: () => {
      setIsSaved(false);
    },
  };
}
