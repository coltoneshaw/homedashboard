/**
Reads one class name from a CSS module. A name the module does not have is a
typo that would otherwise render unstyled, so it throws instead.
*/
export function pick(classes: Readonly<Record<string, string>>, name: string): string {
  const className = classes[name];
  if (className === undefined) throw new Error(`CSS module has no class "${name}"`);
  return className;
}
