import type { ReactNode } from 'react';
import type { DockAdd } from '@/shared/ds';
import type { Module } from './module';

type Tapping = Module & { usePlusTaps: NonNullable<Module['usePlusTaps']> };

interface PlusTapsProperties {
  modules: readonly Module[];
  children: (taps: readonly DockAdd[]) => ReactNode;
}

interface GatherProperties {
  modules: readonly Tapping[];
  taps: readonly DockAdd[];
  children: (taps: readonly DockAdd[]) => ReactNode;
}

/**
Adds one module's taps to the rest. Each module's hook runs in its own
component, so the list of modules can be any length.
*/
function GatherOne({ module, modules, taps, children }: GatherProperties & { module: Tapping }) {
  const mine = module.usePlusTaps();
  return (
    <Gather modules={modules} taps={[...taps, ...mine]}>
      {children}
    </Gather>
  );
}

function Gather({ modules, taps, children }: GatherProperties) {
  const [module, ...rest] = modules;
  return module ? (
    <GatherOne module={module} modules={rest} taps={taps}>
      {children}
    </GatherOne>
  ) : (
    children(taps)
  );
}

/**
What every module on offers in one tap at the top of the dock's Add list.
*/
export function PlusTaps({ modules, children }: PlusTapsProperties) {
  const tapping = modules.filter((module): module is Tapping => module.usePlusTaps !== undefined);
  return (
    <Gather modules={tapping} taps={[]}>
      {children}
    </Gather>
  );
}
