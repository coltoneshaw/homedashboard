import { flushSync } from 'react-dom';

/**
One step of a job. A step only writes or only reads, so the steps of many jobs
can be run side by side.
*/
export type Step = () => void;

/**
The jobs asked for since the last flush.
*/
const phased: Step[][] = [];
const plain: (() => void)[] = [];
const planned = { isPlanned: false };

/**
Runs one step so a step that throws does not stop the others: the first error
is thrown once the flush is done, so it is still reported.
*/
const failures: unknown[] = [];
function attempt(step: () => void) {
  try {
    step();
  } catch (error) {
    failures.push(error);
  }
}

/**
Runs everything asked for, once: step 1 of every job, then step 2 of every
job, and so on, then the plain jobs in the order they were asked. The page is
laid out once for each step, not once for each job. Updates the jobs set are
drawn together when it ends, before the browser paints.
*/
function flush() {
  planned.isPlanned = false;
  const steps = phased.splice(0);
  const after = plain.splice(0);
  flushSync(() => {
    const longest = Math.max(0, ...steps.map((job) => job.length));
    for (let at = 0; at < longest; at += 1) {
      for (const job of steps) attempt(() => job[at]?.());
    }
    for (const job of after) attempt(job);
  });
  const [first] = failures.splice(0);
  if (first !== undefined)
    throw first instanceof Error ? first : new Error('measure step failed', { cause: first });
}

function plan() {
  if (planned.isPlanned) return;
  planned.isPlanned = true;
  queueMicrotask(flush);
}

/**
Asks to measure after this commit, in steps that alternate writing and
reading the page. Every step of every job asked in the same commit runs
before the next step does.
*/
export function measureInSteps(...job: Step[]) {
  phased.push(job);
  plan();
}

/**
Asks to run `job` after this commit and after every stepped job, in the order
asked. For a job that measures and writes as it goes.
*/
export function measureAfter(job: () => void) {
  plain.push(job);
  plan();
}

/**
Runs what is asked for now, until nothing more is asked. For a test that
reads the screen right after drawing it, where the browser's own microtask has
not run yet.
*/
export function flushMeasures() {
  for (let round = 0; round < 5 && (phased.length > 0 || plain.length > 0); round += 1) flush();
}
