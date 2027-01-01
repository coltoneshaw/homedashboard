import type { ComponentProps, ReactNode } from 'react';
import { useLocation } from 'react-router';
import {
  type DockAdd,
  NumbersHiddenContext,
  ReadingContext,
  SchemeToggle,
  WallScreen,
} from '@/shared/ds';
import { AlertHost } from './AlertHost';
import { HereHost } from './HereHost';
import { IdleSeat } from './idle/IdleSeat';
import { AwayButton } from './AwayButton';
import { LockButton } from './LockButton';
import { UpdateButton } from './UpdateButton';
import { LockHost } from './LockHost';
import { useReadingMode } from './reading/useReadingMode';
import { useCanListen } from './useCanListen';
import { useOpenSheet } from './useOpenSheet';
import { useMadeBoardDock } from './useMadeBoardDock';
import { NumbersEye } from './NumbersEye';
import { ParentButton } from './ParentButton';
import { SoundChip, SoundHost } from './SoundHost';
import { ComingUpBell } from './notifications/ComingUpBell';
import { StaleChip } from './StaleChip';
import type { Module } from './module';
import { useRegistry } from './registry';
import { useAddList } from './useAddList';
import { useFamily } from './useFamily';
import { useHere } from './useHere';
import { useWarm } from './useWarm';
import { useNotices } from './useNotices';
import { useNumbersHidden } from './useNumbersHidden';
import { SheetHost } from './SheetHost';
import { TryBar } from './TryBar';
import { useWallPreset } from './useThemes';
import { PhoneNotices } from './PhoneNotices';
import { PlusTaps } from './PlusTaps';
import { useClearShownNotices, usePush } from './usePush';
import { useSession } from './useSession';

type Counts = Readonly<Record<number, number>>;
type Asking = Module & { useAttention: NonNullable<Module['useAttention']> };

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

type Frame = Omit<
  ComponentProps<typeof WallScreen>,
  'nav' | 'people' | 'preset' | 'tools' | 'here'
> & {
  /**
  The faces in the dock. Left out, the family as the server keeps it, each
  with what they have left today; with no server, the sample family.
  */
  people?: ComponentProps<typeof WallScreen>['people'];
};

/**
A wall screen as the shell draws it: the frame from the design system, the
dock filled from the modules that are switched on, each face with what the
modules and the notices say that person has left, each dock icon with what
the notices say about its module, every module's sheets ready to open, the
alerts over all of it, the eye that hides the numbers, a parent's way in
and kid lock at the top, the lock behind every change, who is here (the
ringed face, what a tap on one does, My page and Done), and all of it in the
theme the server says is on.
*/
export function Screen({ children, people, ...frame }: Frame) {
  const { nav, modules, talk, isClosed } = useRegistry();
  const { pathname } = useLocation();
  const canListen = useCanListen();
  const notices = useNotices();
  const family = useFamily();
  const preset = useWallPreset();
  const numbers = useNumbersHidden();
  const here = useHere();
  // Phone notices are a person's, on a phone or computer they signed in on: never a wall's.
  const isBrowser = useSession().data?.deviceKind === 'browser';
  const { state: phone, ...phoneControls } = usePush(isBrowser && here.person !== undefined);
  useClearShownNotices();
  const warm = useWarm();
  const asking = modules.filter((module): module is Asking => module.useAttention !== undefined);

  // What the feed says, by which module's screen it is about. A person's own number is the server's (it already holds their notices).
  const forModule: Record<string, number> = {};
  for (const notice of notices) {
    forModule[notice.module] = (forModule[notice.module] ?? 0) + notice.count;
  }
  const made = useMadeBoardDock();
  const { reading, dock: readingDock } = useReadingMode();
  // Talk to me opens the sheet the module that offers talk names, and is there only while one is on and this screen can listen.
  const { open } = useOpenSheet();
  const adds = useAddList().map((action) => ({
    id: action.id,
    label: action.label,
    icon: action.icon,
    onPick: () => {
      open(action.sheet);
    },
  }));
  const dock = nav.map((item) => {
    const owner = modules.find((module) => module.nav?.to === item.to);
    const count = owner ? forModule[owner.id] : undefined;
    return count === undefined ? item : { ...item, count };
  });
  const items = [...dock, ...made.items];

  const draw = (faces: ComponentProps<typeof WallScreen>['people'], taps: readonly DockAdd[]) => (
    <NumbersHiddenContext value={numbers.isHidden}>
      <ReadingContext value={reading}>
        <WallScreen
          nav={items}
          onIntent={warm}
          preset={preset}
          tools={
            <>
              <UpdateButton />
              <NumbersEye />
              <SchemeToggle />
            </>
          }
          // The bell carries the count of what wants attention: it never folds. The
          // sound pill folds last, only when the title would lose its room.
          says={
            <>
              <StaleChip />
              <ComingUpBell />
            </>
          }
          spare={<SoundChip />}
          status={
            <>
              <ParentButton />
              <LockButton />
              <AwayButton />
            </>
          }
          people={faces}
          here={{
            ...(here.person && { personId: here.person.id }),
            ...(here.actingFor && { actingForId: here.actingFor.id }),
            onFace: here.say,
            onDone: () => {
              void here.done();
            },
          }}
          {...(readingDock && { reading: readingDock })}
          {...(talk !== undefined &&
            canListen && {
              onTalk: () => {
                open(talk);
              },
            })}
          adds={[...taps, ...adds]}
          {...(phone !== 'none' && {
            personControls: <PhoneNotices state={phone} {...phoneControls} />,
          })}
          {...frame}
        >
          <SoundHost />
          <AlertHost />
          <TryBar />
          {children}
          <SheetHost />
          <IdleSeat />
          <LockHost />
          <HereHost />
          {made.dialog}
        </WallScreen>
      </ReadingContext>
    </NumbersHiddenContext>
  );
  // What acts in one tap (a goal's own button) comes first in the Add list.
  // A page the server keeps from this reader reads nothing of its module,
  // so it offers none.
  return (
    <PlusTaps modules={isClosed(pathname) ? [] : modules}>
      {(taps) =>
        people ? (
          draw(people, taps)
        ) : (
          // The server's family comes with what each person really has left; the
          // sample family gets what the modules' sample data says. Either way the
          // screen is drawn at the same place in the tree, so nothing on it is
          // thrown away and started again when the family arrives.
          <RollUp modules={asking} counts={{}}>
            {(counts) =>
              draw(
                family.isSample
                  ? family.people.map((person) => ({ ...person, left: counts[person.id] ?? 0 }))
                  : family.people,
                taps,
              )
            }
          </RollUp>
        )
      }
    </PlusTaps>
  );
}
