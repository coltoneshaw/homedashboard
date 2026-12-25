import { useQuery } from '@tanstack/react-query';

/**
One tile's answer, asked for as a named hook (a query lives in a `.ts` module).
*/
export function useTileAnswer(answer: () => Promise<string>) {
  return useQuery({ queryKey: ['chores', 'today'], queryFn: answer });
}
