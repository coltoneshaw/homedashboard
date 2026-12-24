import { Box, Code, Spoiler, Stack } from '@mantine/core';
import type { ReactNode } from 'react';
import { Text, Title } from '@/shared/ds';
import { usage } from './usage';

interface SpecimenProperties {
  /**
  The part's name as it is imported. Its usage snippet is looked up by this name.
  */
  name: string;
  /**
  When to reach for it, in a sentence or two.
  */
  use: string;
  children: ReactNode;
}

/**
One entry on the design system page: a part, what it is for, how it looks,
and how to write it in a screen. A part with no snippet is an error, so the
page cannot drift from what can actually be reused.
*/
export function Specimen({ name, use, children }: SpecimenProperties) {
  const snippet = usage.get(name);
  if (snippet === undefined) throw new Error(`No usage snippet for "${name}" in usage.ts`);
  const [imported = name] = name.split(/[ ,]/, 1);
  const source = `import { ${imported} } from '@/shared/ds';`;
  return (
    <Stack gap="sm" miw={0}>
      <Stack gap={0}>
        <Title order={4}>{name}</Title>
        <Text size="sm" tone="quiet">
          {use}
        </Text>
      </Stack>
      {/* A specimen wider than the screen (a header with three long pills) scrolls in its own box, never the page. */}
      <Box miw={0} maw="100%" style={{ overflowX: 'auto' }}>
        <Stack gap="sm">{children}</Stack>
      </Box>
      <Spoiler maxHeight={0} showLabel="Show code" hideLabel="Hide code">
        <Code block style={{ whiteSpace: 'pre-wrap' }}>{`${source}\n\n${snippet}`}</Code>
      </Spoiler>
    </Stack>
  );
}
