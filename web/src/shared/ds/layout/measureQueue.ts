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
      for (const job of steps) job[at]?.();
    }
    for (const job of after) job();
  });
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
