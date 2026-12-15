import type { ReactNode } from 'react';
import type { Module } from './module';
import { createRegistry, RegistryContext } from './registry';
import { useModuleSwitches } from './useModuleSwitches';

/**
Makes a list of modules the ones the shell is built from, less any a parent
has switched off. Until the server has said which those are, and when there
is no server to ask, every module is on.
*/
export function RegistryProvider({
  modules,
  children,
}: {
  modules: readonly Module[];
  children: ReactNode;
}) {
  const switches = useModuleSwitches();
  const off = new Set(
    (switches.data?.modules ?? []).filter((each) => !each.isEnabled).map((each) => each.id),
  );
  const on = off.size > 0 ? modules.filter((module) => !off.has(module.id)) : modules;
  return <RegistryContext value={createRegistry(on)}>{children}</RegistryContext>;
}
