import type { ComponentProps, ReactNode } from 'react';
import { Box } from '@mantine/core';
import { matchPath, useLocation, useNavigate } from 'react-router';
import { pageOf } from '@/lib/previewPath';
import { PageBar } from '@/shared/ds';
import type { Module, ModuleRoute } from './module';
import { useRegistry } from './registry';
import { Screen } from './Screen';
import { useIsModulesKnown, useOpenable } from './useCanOpen';
import { StayContext } from './useIdle';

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
/**
Where Back goes when the reader may not open the page above this one.
*/
const TODAY = '/today';

type Frame = ComponentProps<typeof Screen>;

interface PageProperties extends Pick<Frame, 'faces'> {
  /**
  What the page is called, when that depends on what it shows ("Winnie's
  day"). Left out, the title its route declares.
  */
  title?: string;
  /**
  The dock item to light, for a page no module's manifest names: a board a
  parent made. Left out, the module's own, or this address when the module has
  none in the dock, so a person's page marks their face.
  */
  active?: string;
  /**
  What the page shows now, after the title ("December 14 to 20"). Dropped
  first when the header is short; the title is never cut for it.
  */
  detail?: string;
  /**
  The page this one is under, when that depends on what it shows: one
  person's goals are under everyone's. Left out, the parent its route declares.
  */
  parent?: string;
  /**
  Something before the title that says whose page it is: a face.
  */
  lead?: ReactNode;
  /**
  A word or two about the page as a whole, as badges: "Draft until the
  retreat".
  */
  status?: ReactNode;
  /**
  Controls beside the title: `ViewSwitcher` and `PeriodLabel`. Put
  `PeriodNav` in `actions`.
  */
  controls?: ReactNode;
  /**
  Buttons for what can be done here. One main action at most.
  */
  actions?: ReactNode;
  /**
  Controls that fold into More with the screen's own when the header is narrow (Arrange).
  */
  tools?: ReactNode;
  /**
  A whole header of the page's own, in place of the title bar: the wall's
  clock on Today. The trail and the way back are not drawn with it.
  */
  header?: ReactNode;
  /**
  `'long'` on a page read without touching the screen (a review the family
  talks through): whoever is here is kept for a PIN session's idle time
  (`pinIdleSeconds`) instead of the screen's own. Left out, the screen's.
  */
  stay?: 'long';
  /**
  The page fits its window like a board: on a window wider than tall the
  screen never scrolls and the body takes the height between the header and
  the dock, so the dock never sits over a row. What does not fit scrolls
  inside the page's own panels. Narrow or tall, the page scrolls as before.
  */
  isFitted?: boolean;
  /**
  Page not found: the address gives it no place. No module lit in the dock,
  no trail and no way back from the route it may look like, and the title
  takes focus when it is drawn.
  */
  isNowhere?: boolean;
  children: ReactNode;
}

/**
A page of a module: its first one, usually a board, and any under it (a
step, a plan, a list to work through). The body is the page's own, built
from the design system. The frame is not: the shell reads the route's
`title` and `parent` from the module's manifest and draws where this is, the
trail of pages above it, the way back, the module's place lit in the dock
and the controls every screen has. A page never navigates back by hand,
names its own place in the dock or adds the shell's controls itself.
*/
export function Page({
  title,
  active,
  detail,
  parent: givenParent,
  lead,
  status,
  actions,
  tools,
  controls,
  header,
  stay,
  isFitted = false,
  isNowhere = false,
  children,
  ...frame
}: PageProperties) {
  const { modules } = useRegistry();
  const pathname = pageOf(useLocation().pathname);
  const navigate = useNavigate();
  const here = isNowhere ? undefined : placeOf(modules, pathname);
  const canOpen = useOpenable();
  const isKnown = useIsModulesKnown();
  const named = givenParent ?? here?.route.parent;

  // Back, and a place in the trail, only to a page this reader may open:
  // Back goes to the parent, or to Today when the reader may not open it. A
  // closed page is not in the registry, so the walk stops there; no manifest
  // has a page two deep (app/modules.test.ts).
  const above: { label: string; to: string }[] = [];
  let parent = named;
  for (let step = 0; parent !== undefined && step < DEEPEST; step += 1) {
    const place = placeOf(modules, parent);
    if (!place) break;
    if (canOpen(parent)) above.unshift({ label: nameOf(place), to: parent });
    parent = place.route.parent;
  }
  let back: string | undefined;
  // Nothing yet while the server has not said which pages are this reader's.
  if (named !== undefined && isKnown) back = canOpen(named) ? named : TODAY;

  const bar = (
    <PageBar
      title={title ?? (here ? nameOf(here) : '')}
      {...(lead ? { face: lead } : {})}
      {...(detail ? { detail } : {})}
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
      {...(controls ? { controls } : {})}
      // A page's note about itself folds into More with the controls; its own action stays.
      {...(status || tools
        ? {
            tools: (
              <>
                {status}
                {tools}
              </>
            ),
          }
        : {})}
      {...(actions ? { actions } : {})}
      {...(isNowhere ? { isTitleFocused: true } : {})}
    />
  );

  return (
    <StayContext value={stay}>
      <Screen active={active ?? here?.module.nav?.to ?? pathname} header={header ?? bar} {...frame}>
        {isFitted ? <Box mod={{ fits: true }}>{children}</Box> : children}
      </Screen>
    </StayContext>
  );
}
