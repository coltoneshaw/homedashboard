import { createSampleStore } from '@/lib/sampleStore';
import { pillars, sampleYear } from './goalsFixtures';

/**
The words the family chose for the year.
*/
interface YearWords {
  word: string;
  statement: string;
  question: string;
  pillars: readonly [string, string, string];
}

const year = createSampleStore<YearWords>({
  word: sampleYear.word,
  statement: sampleYear.statement,
  question: sampleYear.question,
  pillars: [...pillars],
});

/**
The words the family chose for the year as Admin edits them, until the Year endpoints exist.
*/
export function useYearWords() {
  return [year.useValue(), year.set] as const;
}
