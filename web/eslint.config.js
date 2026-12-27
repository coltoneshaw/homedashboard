import { readdirSync } from 'node:fs';
import js from '@eslint/js';
import globals from 'globals';
import reactHooks from 'eslint-plugin-react-hooks';
import reactRefresh from 'eslint-plugin-react-refresh';
import unicorn from 'eslint-plugin-unicorn';
import { wireFixturesRule } from './lint/wireFixtures.js';
import importX from 'eslint-plugin-import-x';
import { createTypeScriptImportResolver } from 'eslint-import-resolver-typescript';
import jsxA11y from 'eslint-plugin-jsx-a11y';
import tseslint from 'typescript-eslint';

/**
 * One zone per module: a module may not import any other module. What two
 * modules need goes down to shared/ or lib/, or across by id through the
 * registry (a widget, a sheet, a metric). Read from disk so a new module is
 * covered the day its folder appears.
 */
const moduleZones = readdirSync(new URL('src/modules', import.meta.url), { withFileTypes: true })
  .filter((entry) => entry.isDirectory())
  .map((entry) => ({
    target: `./src/modules/${entry.name}`,
    from: './src/modules',
    except: [`./${entry.name}`],
    message:
      'A module never imports another module. Name its widget or sheet by id, or move what both need into shared/.',
  }));

/**
 * Lint policy. Carried from factoryd, the strictest of the projects this
 * template was cut from.
 *
 * Type-aware rules are on: most of what is worth catching here is a type
 * question (a promise nobody awaited, a value narrowed from `any`, a response
 * field that does not exist), and the untyped rule set sees none of it.
 *
 * `--max-warnings 0`, so a warning is an error that reads more politely. When
 * a rule is wrong for a line, disable it at the line with a reason.
 */
// What `no-restricted-imports` refuses, named once: a block that sets the rule
// replaces it whole, so each block lists the ones that apply to its files.
// What `no-restricted-syntax` refuses of an icon, named once for the same reason.
const noHandDrawnIcon = {
  selector: 'JSXOpeningElement[name.name=/^Icon(?!Button$)[A-Z]/]',
  message:
    "Draw an icon with <Icon of={...} /> or an IconButton's `icon` from '@/shared/ds': it has the sizes, the line and the tones (shared/ds/README.md).",
};

const noQuery = {
  name: '@tanstack/react-query',
  importNames: ['useQuery', 'useSuspenseQuery', 'useQueries'],
  message: 'Wrap the query in a named hook in a .ts module (see useNotes).',
};
const noMutation = {
  name: '@tanstack/react-query',
  importNames: ['useMutation'],
  message:
    "Use useChange('METHOD /path', ...) from '@/lib/useChange': it refetches what the route says it makes stale.",
};
const noMantineLooks = {
  name: '@mantine/core',
  importNames: [
    'Button',
    'Badge',
    'Alert',
    'Text',
    'Title',
    'Paper',
    'Card',
    'ActionIcon',
    'Modal',
    'Drawer',
    'Table',
    'Anchor',
    'NumberInput',
  ],
  message:
    "Use the base from '@/shared/ds' (Button, Badge, Callout, Text, Title, Panel, IconButton, Dialog, SidePanel, DataTable, TextLink, NumberField): say what it is for and the look follows.",
};

export default tseslint.config(
  {
    ignores: [
      'dist',
      '../internal/httpapi/webui',
      'test-results',
      'src/lib/wire.ts',
      'src/lib/routes.ts',
    ],
  },
  {
    extends: [
      js.configs.recommended,
      ...tseslint.configs.strictTypeChecked,
      ...tseslint.configs.stylisticTypeChecked,
    ],
    files: ['**/*.{ts,tsx}'],
    languageOptions: {
      ecmaVersion: 2023,
      globals: globals.browser,
      parserOptions: {
        project: ['./tsconfig.app.json', './tsconfig.node.json'],
        tsconfigRootDir: import.meta.dirname,
      },
    },
    linterOptions: {
      // An eslint-disable that no longer suppresses anything is noise that
      // hides the next real one.
      reportUnusedDisableDirectives: 'error',
    },
    plugins: {
      'react-hooks': reactHooks,
      'react-refresh': reactRefresh,
      'import-x': importX,
    },
    settings: {
      'import-x/resolver-next': [
        createTypeScriptImportResolver({ project: './tsconfig.app.json' }),
      ],
    },
    rules: {
      ...reactHooks.configs.recommended.rules,
      // createPolymorphicComponent is Mantine's wrapper that types `component=`;
      // what it returns is a component, which is what this option is for.
      'react-refresh/only-export-components': [
        'error',
        { allowConstantExport: true, extraHOCs: ['createPolymorphicComponent'] },
      ],
      'import-x/order': [
        'error',
        {
          groups: ['builtin', 'external', 'internal', 'parent', 'sibling', 'index'],
          'newlines-between': 'never',
        },
      ],
      'import-x/no-duplicates': 'error',
      'import-x/no-cycle': 'error',
      '@typescript-eslint/restrict-template-expressions': ['error', { allowNumber: true }],
      '@typescript-eslint/consistent-type-imports': ['error', { prefer: 'type-imports' }],
      // A switch over a union names every member, so adding one to the union
      // (or to a Go enum, through wire.ts) lights up every place that decides
      // on it.
      '@typescript-eslint/switch-exhaustiveness-check': [
        'error',
        { considerDefaultExhaustiveForUnions: false, requireDefaultForNonUnion: true },
      ],
      '@typescript-eslint/no-unused-vars': [
        'error',
        { argsIgnorePattern: '^_', varsIgnorePattern: '^_' },
      ],
      // tsconfig's noPropertyAccessFromIndexSignature requires env['X'];
      // without this the two rules demand opposite spellings.
      '@typescript-eslint/dot-notation': ['error', { allowIndexSignaturePropertyAccess: true }],
      eqeqeq: ['error', 'always'],
      'no-console': ['error', { allow: ['warn', 'error'] }],
    },
  },

  // unicorn: opinionated best practices, scoped to source.
  { ...unicorn.configs.recommended, files: ['**/*.{ts,tsx}'] },
  {
    files: ['**/*.{ts,tsx}'],
    rules: {
      'unicorn/prevent-abbreviations': 'off', // React's ref/props/etc. are unavoidable
      'unicorn/no-null': 'off', // null is how React renders nothing, and Mantine's API takes it
      // Components are PascalCase files, everything else camelCase.
      'unicorn/filename-case': ['error', { cases: { camelCase: true, pascalCase: true } }],
    },
  },

  // JSX accessibility.
  { ...jsxA11y.flatConfigs.recommended, files: ['**/*.tsx'] },

  // Structure. lib and shared are the layers every module builds on, so a
  // dependency from either into a module or the app shell inverts the stack.
  // The design system and the board engine are each imported through their
  // index, so what is behind it stays free to move.
  {
    files: ['src/**/*.{ts,tsx}'],
    rules: {
      'import-x/no-restricted-paths': [
        'error',
        {
          zones: [
            {
              target: './src/lib',
              from: ['./src/modules', './src/shared', './src/app'],
              message: 'lib is the bottom layer; move the shared part into lib instead.',
            },
            {
              target: './src/shared',
              from: ['./src/modules', './src/app'],
              message:
                'shared/ knows no module; a component that needs one belongs in that module.',
            },
            {
              target: [
                './src/app',
                './src/modules',
                './src/test',
                './src/shared/ui',
                './src/shared/board',
                './src/shared/admin',
                './src/shared/sample',
              ],
              from: './src/shared/ds',
              except: ['./index.ts'],
              message: "Import the design system from '@/shared/ds'; its folders are private.",
            },
            {
              target: ['./src/app', './src/modules', './src/test'],
              from: './src/shared/board',
              except: ['./index.ts'],
              message: "Import the board engine from '@/shared/board'; its files are private.",
            },
            {
              target: ['./src/app', './src/modules', './src/test'],
              from: './src/shared/admin',
              except: ['./index.ts'],
              message: "Import the Admin kit from '@/shared/admin'; its files are private.",
            },
            {
              target: './src/shared/ds',
              from: ['./src/shared/board', './src/shared/admin', './src/shared/sample'],
              message: 'The design system is the bottom of shared/ and knows nothing above it.',
            },
            {
              target: './src/modules',
              from: './src/app',
              message:
                'a module must not import the app shell; the shell is built from the modules.',
            },
            ...moduleZones,
          ],
        },
      ],
    },
  },

  // Fetching. A component reads data; how that data is cached, keyed and
  // retried is a separate job with a name, so useQuery lives in a named hook in
  // a .ts module (see modules/system/useHealth.ts).
  {
    files: ['src/**/*.tsx'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          paths: [noQuery],
        },
      ],
    },
  },

  // The bases. Outside the design system a button, a badge, a message, words,
  // a heading and a box say what they are for (`kind`, `tone`) and the look follows; nobody picks a
  // color or a variant for one. The query rule is repeated because a later
  // block replaces the rule whole.
  {
    files: ['src/**/*.tsx'],
    ignores: ['src/shared/ds/base/**', 'src/shared/ds/theme/**'],
    rules: {
      'no-restricted-imports': [
        'error',
        {
          paths: [noQuery, noMantineLooks],
        },
      ],
    },
  },

  // Icons. An icon is `<Icon of={IconPencil} />` or the `icon` of an
  // `IconButton`: five sizes, one weight of line, and a tone for its state.
  // Nobody draws a Tabler icon directly, with a size or a color of its own.
  {
    files: ['src/**/*.tsx'],
    ignores: ['src/shared/ds/base/Icon.tsx', 'src/shared/ds/base/IconButton.tsx'],
    rules: { 'no-restricted-syntax': ['error', noHandDrawnIcon] },
  },

  // A module's writes and its clock. A write is `useChange`, which reads what
  // the route's `kit.Tells` makes stale again, so a module never wires a
  // mutation and its invalidation by hand. And the time is `useNow`, the
  // server's clock in the household's zone, with `lib/dates` for days: the
  // screen's own clock is in the wrong zone on a phone and plain wrong on a
  // wall. The import rule is repeated whole because a later block replaces it.
  {
    files: ['src/modules/**/*.ts', 'src/shared/admin/**/*.ts'],
    rules: { 'no-restricted-imports': ['error', { paths: [noMutation] }] },
  },
  {
    files: ['src/modules/**/*.tsx'],
    rules: { 'no-restricted-imports': ['error', { paths: [noQuery, noMantineLooks, noMutation] }] },
  },
  {
    files: ['src/modules/**/*.{ts,tsx}'],
    rules: {
      'no-restricted-syntax': [
        'error',
        noHandDrawnIcon,
        {
          selector: "NewExpression[callee.name='Date']",
          message:
            "Use useNow() from '@/shared/board' for now and today, and '@/lib/dates' to move or write a day.",
        },
        {
          selector: "CallExpression[callee.object.name='Date'][callee.property.name='now']",
          message:
            "Use useNow() from '@/shared/board': the clock is the server's, not this screen's.",
        },
      ],
    },
  },

  // Test helpers export render functions, not components; fast refresh does
  // not apply to them.
  {
    files: ['src/test/**/*.tsx'],
    rules: { 'react-refresh/only-export-components': 'off' },
  },

  // A test builds what the server sends with the builders in wireFixtures, so
  // a new required field on the wire is filled in one place.
  {
    files: ['src/**/*.test.{ts,tsx}'],
    plugins: { local: { rules: { 'wire-fixtures': wireFixturesRule } } },
    rules: { 'local/wire-fixtures': 'error' },
  },

  // Node-side files: Playwright specs and tool configs run in Node, not the
  // browser, and are not React.
  {
    files: ['e2e/**/*.ts', '*.config.ts'],
    languageOptions: { globals: globals.node },
  },
);
