import type { ReactNode } from 'react';
import { matchPath, useLocation, useNavigate } from 'react-router';
import { PageBar, SchemeToggle } from '@/shared/ds';
import type { Module, ModuleRoute } from './module';
import { useRegistry } from './registry';
import { Screen } from './Screen';

interface Place {
  module: Module;
  route: ModuleRoute;
}

function placeOf(modules: readonly Module[], address: string): Place | undefined {
  for (const module of modules) {
    const route = module.routes?.find((each) => matchPath(each.path, address) !== null);
    if (route) return { module, route };
  }
  return undefined;
}

const nameOf = (place: Place) => place.route.title ?? place.module.name;

// A trail longer than this is a mistake in a manifest (a page that is its own parent).
const DEEPEST = 6;

interface PageProperties {
  /**
  What the page is called, when that depends on what it shows ("Winnie's
  day"). Left out, the title its route declares.
  */
  title?: string;
  /**
  A word or two about the page as a whole, as badges: "Draft until the
  retreat".
  */
  status?: ReactNode;
  /**
  Buttons for what can be done here. One main action at most.
  */
  actions?: ReactNode;
  children: ReactNode;
}

/**
A page of a module that is not a board: a step, a plan, a list to work
through. The body is the page's own, built from the design system. The frame
is not: the shell reads the route's `title` and `parent` from the module's
manifest and draws where this is, the trail of pages above it, the way back,
the module's place lit in the dock and the controls every screen has. A page
never navigates back by hand or names its own place in the dock.
*/
export function Page({ title, status, actions, children }: PageProperties) {
  const { modules } = useRegistry();
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const here = placeOf(modules, pathname);

  const above: { label: string; to: string }[] = [];
  let parent = here?.route.parent;
  while (parent !== undefined && above.length < DEEPEST) {
    const place = placeOf(modules, parent);
    if (!place) break;
    above.unshift({ label: nameOf(place), to: parent });
    parent = place.route.parent;
  }
  const back = here?.route.parent;

  return (
    <Screen
      active={here?.module.nav?.to ?? ''}
      header={
        <PageBar
          title={title ?? (here ? nameOf(here) : '')}
          crumbs={above.map((crumb) => ({
            label: crumb.label,
            onOpen: () => {
              void navigate(crumb.to);
            },
          }))}
          {...(back === undefined
            ? {}
            : {
                onBack: () => {
                  void navigate(back);
                },
              })}
          actions={
            <>
              {status}
              {actions}
              <SchemeToggle />
            </>
          }
        />
      }
    >
      {children}
    </Screen>
  );
}
