type ClassName = string | false | null | undefined;

/**
A caller's own class, passed through untouched: `cx(classes, 'root', { className })`.
*/
interface Extra {
  className: string | undefined;
}

/**
Builds a `className` from a CSS module.

Each name is looked up in the module; falsy entries are dropped, so
`cond && 'active'` reads naturally. A caller's own `className` goes last as
`{ className }` and is appended as it is.

    cx(classes, 'root', done && 'done', { className })

A name the module does not have is a typo that would otherwise render
unstyled, so it throws in development and in tests. In a production build it
is skipped.

This exists because the tsconfig makes the plain spellings unusable:
`classes.root` does not compile under noPropertyAccessFromIndexSignature, and
`classes['root']` is `string | undefined`, which a `className` prop refuses
under exactOptionalPropertyTypes.
*/
export function cx(classes: CSSModuleClasses, ...names: (ClassName | Extra)[]): string {
  const out: string[] = [];
  for (const name of names) {
    if (name === false || name === null || name === undefined || name === '') continue;
    if (typeof name === 'object') {
      if (name.className !== undefined && name.className !== '') out.push(name.className);
      continue;
    }
    const found = classes[name];
    if (found === undefined) {
      if (import.meta.env.DEV) throw new Error(`cx: the CSS module has no class "${name}"`);
      continue;
    }
    out.push(found);
  }
  return out.join(' ');
}
