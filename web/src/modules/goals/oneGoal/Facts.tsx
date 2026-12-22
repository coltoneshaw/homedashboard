import { Box } from '@mantine/core';
import { Text } from '@/shared/ds';
import classes from './oneGoal.module.css';

interface FactsProperties {
  /**
  What the facts are about, for a screen reader.
  */
  label: string;
  facts: readonly { name: string; value: string }[];
}

/**
Facts as a name and its value on one line each: "Pillar  Physical".
*/
export function Facts({ label, facts }: FactsProperties) {
  return (
    <Box component="dl" className={classes['facts']} aria-label={label}>
      {facts.map((fact) => (
        <Box key={fact.name} className={classes['fact']}>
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
