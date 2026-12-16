import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useChange } from '@/lib/useChange';
import { api } from '@/lib/api';
import { qk } from '@/lib/queryKeys';
import { remember, remembered } from '@/lib/remembered';
import type { Module, ModuleList } from '@/lib/wire';

const REMEMBERED = 'wall.modules';

/**
What the server last said to this screen, if it is still in a shape this
build reads.
*/
function lastSaid(): readonly Module[] | undefined {
  try {
    const kept: unknown = JSON.parse(remembered(REMEMBERED) ?? 'null');
    if (!Array.isArray(kept)) return undefined;
    const isModule = (each: unknown): each is Module =>
      typeof each === 'object' &&
      each !== null &&
      'id' in each &&
      'isEnabled' in each &&
      'pages' in each &&
      Array.isArray(each.pages);
    return kept.every((each) => isModule(each)) ? kept : undefined;
  } catch {
    return undefined;
  }
}

/**
Every module as the server knows it: whether this family has it on, and
which of its pages whoever is at this screen may open.
*/
export function useModuleSwitches() {
  return useQuery({
    queryKey: qk.modules.all(),
    queryFn: async (): Promise<ModuleList> => {
      const list = await api('GET /modules');
      remember(REMEMBERED, JSON.stringify(list.modules));
      return list;
    },
    // A screen with no server behind it has everything on, at once.
    retry: false,
    staleTime: 30_000,
  });
}

/**
The modules as the server says this reader has them. Until it answers, what
it last said to this screen, so a page that is kept from the wall does not
show in the dock while the wall starts. Undefined when there is no server.
*/
export function useModulesSaid(): readonly Module[] | undefined {
  const switches = useModuleSwitches();
  if (switches.data) return switches.data.modules;
  return switches.isPending ? lastSaid() : undefined;
}

/**
Switches one module on or off. The list the server answers with is what
every reader sees next, so the dock and the boards follow at once.
*/
export function useSwitchModule() {
  const client = useQueryClient();
  return useChange(
    'PUT /modules/{id}',
    ({ id, isEnabled }: { id: string; isEnabled: boolean }) => ({
      path: { id },
      body: { isEnabled },
    }),
    {
      after: (list) => {
        client.setQueryData(qk.modules.all(), list);
      },
    },
  );
}
