import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useChange } from '@/lib/useChange';
import { call } from '@/lib/api';
import { askWithin } from '@/lib/askWithin';
import { qk } from '@/lib/queryKeys';
import { remember, remembered } from '@/lib/remembered';
import type { Module, ModuleList, Session } from '@/lib/wire';
import { readerOf, useSession } from './useSession';

const REMEMBERED = 'wall.modules';

/**
What the server last said to this screen, for each reader it said it to (by
a person's id, "nobody" for the bare wall), in a shape this build reads.
*/
function saidBefore(): Map<string, readonly Module[]> {
  const out = new Map<string, readonly Module[]>();
  try {
    const kept: unknown = JSON.parse(remembered(REMEMBERED) ?? 'null');
    if (typeof kept !== 'object' || kept === null || Array.isArray(kept)) return out;
    const isModule = (each: unknown): each is Module =>
      typeof each === 'object' &&
      each !== null &&
      'id' in each &&
      'isEnabled' in each &&
      'pages' in each &&
      Array.isArray(each.pages);
    for (const [reader, modules] of Object.entries(kept)) {
      if (Array.isArray(modules) && modules.every((each) => isModule(each)))
        out.set(reader, modules);
    }
  } catch {
    // Nothing kept in a shape this build reads.
  }
  return out;
}

function readerKey(session: Session | undefined) {
  return readerOf(session) ?? 'nobody';
}

/**
The reader the screen last drew for, before it knows who it is now.
*/
const LAST_READER = 'wall.modules.reader';

/**
How long the screen waits for the list of pages, as long as it waits to hear
who it is (`useSession`).
*/
const MODULES_WAIT_MS = 15_000;

/**
Every module as the server knows it: whether this family has it on, and
which of its pages whoever is at this screen may open.
*/
export function useModuleSwitches() {
  const client = useQueryClient();
  return useQuery({
    queryKey: qk.modules.all(),
    queryFn: async ({ signal }): Promise<ModuleList> => {
      const asked = readerOf(client.getQueryData<Session>(qk.session.all()));
      // A list that never answers fails like one that refused, so the shell
      // says so with Try again rather than staying blank.
      const list = await askWithin(MODULES_WAIT_MS, signal, (asked) =>
        call('GET /modules', undefined, { signal: asked }),
      );
      const answered = readerOf(client.getQueryData<Session>(qk.session.all()));
      // Kept only for the reader it was asked as: not when it was called off,
      // the reader changed while it was on its way, or the screen did not know
      // yet who it is (the server answered whoever its cookie says, which may
      // be a parent, and is not the bare wall's list).
      if (asked === undefined || asked !== answered || signal.aborted) return list;
      const reader = asked ?? 'nobody';
      const kept = saidBefore();
      kept.set(reader, list.modules);
      remember(REMEMBERED, JSON.stringify(Object.fromEntries(kept)));
      remember(LAST_READER, reader);
      return list;
    },
    // A screen with no server behind it has everything on, at once.
    retry: false,
    // A failed list stays failed until Try again: a part mounting later does
    // not ask again, which would read as "on its way" and draw the screen.
    retryOnMount: false,
  });
}

/**
The modules as the server says this reader has them, and whether that is
this reader's answer. Until it answers, what it last said to this reader on
this screen, so the dock is there at once and a page kept from the wall does
not show in it while the wall starts. Never what it said to someone else:
the server's list for a parent holds Admin, a kid's does not. With nothing
said to this reader yet, no module (`isTheirs` false). Undefined when there
is no server, and every page is there.
*/
export function useModulesSaid(): Said | undefined {
  return saidTo(useModuleSwitches(), useSession().data);
}

interface Said {
  modules: readonly Module[];
  isTheirs: boolean;
  /**
  Every widget this reader may see a tile of, from the server's own answer:
  undefined until it answers (what was remembered holds only the modules).
  */
  widgets?: readonly string[];
}

function saidTo(
  switches: ReturnType<typeof useModuleSwitches>,
  session: Session | undefined,
): Said | undefined {
  if (switches.data) {
    return { modules: switches.data.modules, isTheirs: true, widgets: switches.data.widgets };
  }
  // A list that failed stays failed while it is asked again, so the shell
  // keeps saying so rather than going blank (a refetch with nothing to show
  // is pending again).
  if (!switches.isPending || switches.errorUpdateCount > 0) return undefined;
  const reader = session === undefined ? remembered(LAST_READER) : readerKey(session);
  const last = reader === undefined ? undefined : saidBefore().get(reader);
  return last ? { modules: last, isTheirs: true } : { modules: [], isTheirs: false };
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
