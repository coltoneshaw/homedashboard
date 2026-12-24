import { matchPath } from 'react-router';
import { useRegistry } from './registry';
import { useModulesSaid } from './useModuleSwitches';

/**
Whether the server's list of pages is this reader's: false while it is on
its way and nothing was said to this reader before. With no list at all
(the read failed) the registry has no module, so `useCanOpen` says no; only
the serverless screen keeps every page. The shell shows the failure in place
of any page.
*/
export function useIsModulesKnown(): boolean {
  return useModulesSaid()?.isTheirs !== false;
}

/**
Whether this reader may open the page at `to`: a path, with a hash or a
query or not. True only when the server's list is theirs, a page of a module
on it answers that path, and the best match for it is not a page the server
kept from them. A path no page matches is false, never an
error. A tile links, and a page draws Back, only when this says yes.
*/
export function useCanOpen(to: string): boolean {
  return useOpenable()(to);
}

/**
`useCanOpen` for many paths at once, as a page's trail asks it.
*/
export function useOpenable(): (to: string) => boolean {
  const { modules, isClosed } = useRegistry();
  const isKnown = useIsModulesKnown();
  return (to) => {
    const path = pathOf(to);
    // A page the server keeps from them is no page, even where an open route
    // with a parameter would take its address (a closed /goals/year).
    return isKnown && isPageIn(modules, path) && !isClosed(path);
  };
}

const pathOf = (to: string) => to.split(/[?#]/u, 1)[0] ?? '';

function isPageIn(modules: ReturnType<typeof useRegistry>['modules'], path: string) {
  return modules.some((module) =>
    (module.routes ?? []).some((route) => matchPath(route.path, path) !== null),
  );
}
