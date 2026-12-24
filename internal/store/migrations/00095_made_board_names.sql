-- A made board's name is the household's: no two made boards share one, case
-- aside. A name that already clashes is kept on its first board (the oldest)
-- and the later ones get a number after it ("Kitchen 2"), the next number no
-- board has, cut to fit the 40 characters. Nothing is deleted.

-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
    r record;
    n integer;
    candidate text;
BEGIN
    FOR r IN SELECT id, name FROM made_boards ORDER BY id LOOP
        IF EXISTS (SELECT 1 FROM made_boards o WHERE o.id < r.id AND lower(o.name) = lower(r.name)) THEN
            n := 2;
            LOOP
                candidate := rtrim(left(r.name, 40 - length(' ' || n))) || ' ' || n;
                EXIT WHEN NOT EXISTS (SELECT 1 FROM made_boards o WHERE lower(o.name) = lower(candidate));
                n := n + 1;
            END LOOP;
            UPDATE made_boards SET name = candidate WHERE id = r.id;
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

CREATE UNIQUE INDEX made_boards_name_key ON made_boards (lower(name));

-- +goose Down
DROP INDEX made_boards_name_key;
