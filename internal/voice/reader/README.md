# The in-house reader

What the reader is given, and how it was measured.

| File | What it is |
| --- | --- |
| `instruction.txt` | The instruction the model reads before each sentence. |
| `grammar.gbnf` | The grammar its answer must follow. |
| `model.txt` | The llama.cpp build and the model it was measured on. |
| `sets/set58/` | The set of 58 sentences and the answers wanted. |
| `sets/holdout1/`, `sets/holdout2/`, `sets/holdout3/` | The reviewer's sets of 16, each with its answers. |
| `runs/` | The recorded runs that `score.txt` scores: each row's id, time and answer. |
| `score.txt` | The measurement: every file above by hash, the score of each run, the times. |

The sets use sample people only: Alex, Jo, Fi and Wren.

## The bar

On the set of 58, at 8 threads:

- at least 53 right and at most 2 wrong
- a median of at most 3 s and a worst of at most 8 s

On a fresh set, no more than one row worse than the setting it replaces.

## The lock

`lock_test.go` holds `score.txt` to the files beside it. No model runs in a test or in CI.
The test checks only the recorded runs and the hashes:

- every file here is named in `score.txt` with its sha256, and every file named is here
- each recorded run, scored again by `scorer_test.go`, gives the score `score.txt` says
- the run on the set of 58 meets the bar, and its median and worst match `score.txt`
- the fresh set is no more than one row worse than the setting it replaced

So a change to the instruction, the grammar or the model fails the test until it brings a new
measured run and a new `score.txt` naming the same hashes and meeting the bar.

The lock proves agreement, not where a run came from. It shows that `score.txt` names the
same hashes as the files and that the recorded runs meet the bar. It cannot show that a run
really came from the model: a made-up run that meets the bar passes it. Only review stops
that, so a change to the reader is reviewed with the run's raw output attached.

`scorer_test.go` is the scorer from the measuring run (`score.py`), in Go, with the same rules:
the same stop words, stems, units, number words, server limits and matching.

## The runs

The runs are the measuring run's output, trimmed to `id`, `wall`, `parse_fail` and `proposal`:

- `runs/set58.jsonl` from `A-58.jsonl`, sha256 `1c2e28cbfeff269a7bc225b7b12de0de2ee82095eb99062cf1b5572de3fd4765`
- `runs/holdout3.jsonl` from `A-holdout3.jsonl`, sha256 `7da56414d15b54cc81ea6ea829c83dbfb0c0c680ff15bb7a0e169951eddce321`

`scorer/` checks the scorer, not the reader. It holds the other setting's runs, trimmed the same way:

- `scorer/S-58.jsonl` from `S-58.jsonl`, sha256 `232133f299a9bc76fb31a7631721b220a8cdff8fbe60c9682d1dcc66e6646b6c`
- `scorer/S-holdout3.jsonl` from `S-holdout3.jsonl`, sha256 `e8b52166ac9040ebc6101024c56f39b9103c37e2d6d40a7ef5bfac2420cdd6a8`

`scorer/verdicts.json` is what `score.py` said for each row of all four runs, by row id.
`rows_test.go` scores each run in Go and holds every row to it.

## The sets are seen now

holdout1, holdout2 and holdout3 were unseen when the reader was measured. They are in this
repository now, so anyone who reads it has seen them, and a reader could be tuned to them.
They stay here to show the score, but they no longer count as fresh.

A future change to the instruction, the grammar or the model needs a fresh unseen set from a
reviewer: run on it once, record the run here, and add its score and its fresh-set line to
`score.txt`.

## A new score

1. Measure the new setting on the set of 58 and on the reviewer's fresh set, at 8 threads.
2. Put the runs in `runs/`, trimmed as above, and the fresh set in `sets/`.
3. Write `score.txt`: every file's sha256 (`sha256sum`), each run's score line, the times
   and the fresh-set line.
4. `go test ./internal/voice/reader/` must pass.
5. Attach the raw output of each run to the pull request, for review.
