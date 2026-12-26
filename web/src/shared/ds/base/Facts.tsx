import { Box } from '@mantine/core';
import { pick } from '../internal/pick';
import classes from './Facts.module.css';
import { Text } from './Text';

/**
One name and its value: "Pillar  Physical".
*/
export interface Fact {
  name: string;
  value: string;
}

interface FactsProperties {
  /**
  What the facts are about, for a screen reader.
  */
  label: string;
  facts: readonly Fact[];
}

/**
Names and their values, one pair to a line, the values lined up: a description list.
No facts draws nothing.
*/
export function Facts({ label, facts }: FactsProperties) {
  if (facts.length === 0) {
    return null;
  }
  return (
    <Box component="dl" className={pick(classes, 'facts')} aria-label={label}>
      {facts.map((fact) => (
        <Box key={fact.name} className={pick(classes, 'fact')}>
          <Text component="dt" tone="quiet">
            {fact.name}
          </Text>
          <Text component="dd" kind="strong">
            {fact.value}
          </Text>
        </Box>
      ))}
    </Box>
  );
}
