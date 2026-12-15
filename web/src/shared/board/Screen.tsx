import type { ComponentProps, ReactNode } from 'react';
import { samplePeople, WallScreen } from '@/shared/ds';
import { AlertHost } from './AlertHost';
import type { Module } from './module';
import { useRegistry } from './registry';
import { useNotices } from './useNotices';
import { useOpenSheet } from './useOpenSheet';

type Counts = Readonly<Record<number, number>>;
type Asking = Module & { useAttention: NonNullable<Module['useAttention']> };

/**
Every sheet the modules offer, kept mounted. The one the address names is given its subject.
*/
function SheetHost() {
  const { sheets } = useRegistry();
  const { openId, subject, close } = useOpenSheet();
  return sheets.map((sheet) => (
    <sheet.Component
      key={sheet.id}
      subject={sheet.id === openId ? subject : undefined}
      onClose={close}
    />
  ));
}

interface RollUpProperties {
  modules: readonly Asking[];
  counts: Counts;
  children: (counts: Counts) => ReactNode;
}

/**
Adds one module's counts to the rest. Each module's hook runs in its own
component, so the list of modules can be any length.
*/
function RollUpOne({
  module,
  rest,
  counts,
  children,
}: RollUpProperties & { module: Asking; rest: readonly Asking[] }) {
  const mine = module.useAttention();
  const sum: Record<number, number> = { ...counts };
  for (const [personId, count] of Object.entries(mine)) {
    sum[Number(personId)] = (sum[Number(personId)] ?? 0) + count;
  }
  return (
    <RollUp modules={rest} counts={sum}>
      {children}
    </RollUp>
  );
}

/**
What every module says each person still has to do, added together.
*/
function RollUp({ modules, counts, children }: RollUpProperties) {
  const [module, ...rest] = modules;
  return module ? (
    <RollUpOne module={module} rest={rest} modules={rest} counts={counts}>
      {children}
    </RollUpOne>
  ) : (
    children(counts)
  );
}

type Frame = Omit<ComponentProps<typeof WallScreen>, 'nav' | 'people'> & {
  /**
  The faces in the dock. Left out, the family, each with what the modules
  say they have left.
  */
  people?: ComponentProps<typeof WallScreen>['people'];
};

/**
A wall screen as the shell draws it: the frame from the design system, the
dock filled from the modules that are switched on, each face with what the
modules and the notices say that person has left, each dock icon with what
the notices say about its module, every module's sheets ready to open, and
the alerts over all of it.
*/
export function Screen({ children, people, ...frame }: Frame) {
  const { nav, modules } = useRegistry();
  const notices = useNotices();
  const asking = modules.filter((module): module is Asking => module.useAttention !== undefined);

  // What the feed says, by who it is for and by which module's screen it is about.
  const forPerson: Record<number, number> = {};
  const forModule: Record<string, number> = {};
  for (const notice of notices) {
    if (notice.personId !== undefined) {
      forPerson[notice.personId] = (forPerson[notice.personId] ?? 0) + notice.count;
    }
    forModule[notice.module] = (forModule[notice.module] ?? 0) + notice.count;
  }
  const dock = nav.map((item) => {
    const owner = modules.find((module) => module.nav?.to === item.to);
    const count = owner ? forModule[owner.id] : undefined;
    return count === undefined ? item : { ...item, count };
  });

  const draw = (faces: ComponentProps<typeof WallScreen>['people']) => (
    <WallScreen
      nav={dock}
      people={faces.map((face) => ({ ...face, left: face.left + (forPerson[face.id] ?? 0) }))}
      {...frame}
    >
      {children}
      <SheetHost />
      <AlertHost />
    </WallScreen>
  );
  if (people) return draw(people);
  return (
    <RollUp modules={asking} counts={{}}>
      {(counts) =>
        draw(samplePeople.map((person) => ({ ...person, left: counts[person.id] ?? 0 })))
      }
    </RollUp>
  );
}
