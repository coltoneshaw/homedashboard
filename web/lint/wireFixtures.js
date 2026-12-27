/**
 * A local lint rule: a test builds what the server sends only through the
 * builders in `src/test/wireFixtures.ts`, so a new required field on a
 * response is filled in one place. An object literal is refused when its type
 * is an interface from `src/lib/wire.ts` that a route in `src/lib/routes.ts`
 * answers with, itself or as a part, and that has a required field beyond a
 * single list (`{ notices: [] }` passes). What a test sends (asks, bodies)
 * and a builder's `Partial<...>` overrides are not such types, so they pass.
 */
import { ESLintUtils } from '@typescript-eslint/utils';

const WIRE = /[\\/]src[\\/]lib[\\/]wire\.ts$/;
const ROUTES = /[\\/]src[\\/]lib[\\/]routes\.ts$/;

function wireSymbol(type) {
  const symbol = type.aliasSymbol ?? type.getSymbol();
  const declaration = symbol?.getDeclarations()?.[0];
  return declaration &&
    symbol.getName() !== '__type' &&
    WIRE.test(declaration.getSourceFile().fileName)
    ? symbol
    : undefined;
}

// Every wire type a route answers with, and every wire type inside one.
function answered(program, checker) {
  const routes = program.getSourceFiles().find((file) => ROUTES.test(file.fileName));
  const found = new Set();
  if (!routes) return found;
  const seen = new Set();
  const walk = (type) => {
    if (seen.has(type)) return;
    seen.add(type);
    if (type.isUnion() || type.isIntersection()) {
      for (const each of type.types) walk(each);
      return;
    }
    const symbol = wireSymbol(type);
    if (symbol) found.add(symbol);
    for (const argument of checker.getTypeArguments?.(type) ?? []) walk(argument);
    if (symbol || checker.isArrayType(type)) {
      for (const property of type.getProperties()) {
        walk(checker.getNonNullableType(checker.getTypeOfSymbol(property)));
      }
    }
  };
  const table = routes.statements.find((each) => each.name?.text === 'Routes');
  if (!table) return found;
  for (const route of checker.getTypeAtLocation(table).getProperties()) {
    const response = checker.getTypeOfSymbol(route).getProperty('response');
    if (response) walk(checker.getNonNullableType(checker.getTypeOfSymbol(response)));
  }
  return found;
}

// A list and nothing else, `{ notices: Notice[] }`, or nothing required at all.
function isBareList(type, checker) {
  const required = type.getProperties().filter((property) => (property.flags & 16_777_216) === 0); // ts.SymbolFlags.Optional
  return (
    required.length === 0 ||
    (required.length === 1 && checker.isArrayType(checker.getTypeOfSymbol(required[0])))
  );
}

// Spreads from a builder bring the required fields the literal does not write,
// `{ ...recipeDay(), date }`: the builder filled them, so the literal only changes some.
function spreadsAll(node, type, services, checker) {
  const required = type.getProperties().filter((property) => (property.flags & 16_777_216) === 0);
  const spreads = node.properties
    .filter((property) => property.type === 'SpreadElement')
    .map((property) =>
      checker.getTypeAtLocation(services.esTreeNodeToTSNodeMap.get(property.argument)),
    );
  const written = new Set(
    node.properties
      .filter((property) => property.type === 'Property' && property.key.type === 'Identifier')
      .map((property) => property.key.name),
  );
  const spreadHas = (name) =>
    spreads.some((spread) => {
      const found = spread.getProperty(name);
      return found !== undefined && (found.flags & 16_777_216) === 0;
    });
  // A row from a builder with a field or two written over it is built, not hand made.
  return (
    required.some((each) => spreadHas(each.getName())) &&
    required.every((each) => spreadHas(each.getName()) || written.has(each.getName()))
  );
}

let cache;

export const wireFixturesRule = ESLintUtils.RuleCreator.withoutDocs({
  meta: {
    type: 'problem',
    messages: {
      handBuilt: 'Build {{name}} with a builder from @/test/wireFixtures, not by hand.',
    },
    schema: [],
  },
  defaultOptions: [],
  create(context) {
    const services = ESLintUtils.getParserServices(context);
    const program = services.program;
    const checker = program.getTypeChecker();
    if (cache?.program !== program) cache = { program, answered: answered(program, checker) };
    return {
      ObjectExpression(node) {
        // `...(isDone && { doneOn })` only changes a row built elsewhere.
        let up = node.parent;
        while (up.type === 'LogicalExpression' || up.type === 'ConditionalExpression')
          up = up.parent;
        if (up.type === 'SpreadElement') return;
        const contextual = checker.getContextualType(services.esTreeNodeToTSNodeMap.get(node));
        if (!contextual) return;
        for (const type of contextual.isUnion() ? contextual.types : [contextual]) {
          const symbol = wireSymbol(type);
          if (
            symbol &&
            cache.answered.has(symbol) &&
            !isBareList(type, checker) &&
            !spreadsAll(node, type, services, checker)
          ) {
            context.report({ node, messageId: 'handBuilt', data: { name: symbol.getName() } });
            return;
          }
        }
      },
    };
  },
});
