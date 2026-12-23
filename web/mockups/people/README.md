# Mockups for #405 (W1, W2, W4, W6)

Throwaway design files. Never built, never merged.

- `screen.html` draws one mock screen from its query (`q`, `opt`, `who`, `page`, `pin`, `dialog`, `theme`).
- `shoot.cjs` renders every option frame and composes the sheets into `/tmp/claude-1000/design-people/`.

Run from `web/`: serve it with `python3 -m http.server 8507 --bind 127.0.0.1`, then `node mockups/people/shoot.cjs`.
Yellow tags in the frames mark PIN and who-sees rules for the strict review.
