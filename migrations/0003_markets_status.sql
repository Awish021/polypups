ALTER TABLE markets
    ALTER COLUMN status SET DEFAULT 'draft';

ALTER TABLE markets
    ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();

UPDATE markets
SET status = 'draft',
    updated_at = now()
WHERE status NOT IN ('draft', 'active', 'closed');

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'markets_status_check'
    ) THEN
        ALTER TABLE markets
            ADD CONSTRAINT markets_status_check CHECK (status IN ('draft', 'active', 'closed'));
    END IF;
END;
$$;

CREATE UNIQUE INDEX IF NOT EXISTS markets_active_unique
    ON markets (status)
    WHERE status = 'active';

-- atlas:down
DROP INDEX IF EXISTS markets_active_unique;
ALTER TABLE markets DROP CONSTRAINT IF EXISTS markets_status_check;
ALTER TABLE markets
    ALTER COLUMN status SET DEFAULT 'open';
ALTER TABLE markets
    DROP COLUMN IF EXISTS updated_at;
