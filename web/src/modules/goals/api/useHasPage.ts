import { useModuleSwitches } from '@/shared/board';

/**
Whether this reader may open a page of the app, from the list of pages the server sent them. Another module's page is
named by its address, never imported.
*/
export function useHasPage(address: string): boolean {
  const modules = useModuleSwitches().data?.modules ?? [];
  return modules.some((each) => each.pages.includes(address));
}
