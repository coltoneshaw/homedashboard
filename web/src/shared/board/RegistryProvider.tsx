import type { ReactNode } from 'react';
import type { Module } from './module';
import { createRegistry, RegistryContext } from './registry';

/**
Makes a list of modules the ones the shell is built from.
*/
export function RegistryProvider({
  modules,
  children,
}: {
  modules: readonly Module[];
  children: ReactNode;
}) {
  return <RegistryContext value={createRegistry(modules)}>{children}</RegistryContext>;
}
