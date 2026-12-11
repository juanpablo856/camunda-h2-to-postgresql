--Disable All Constraints
DO $$
DECLARE
    r RECORD;
BEGIN
    FOR r IN SELECT table_name
              FROM information_schema.tables
              WHERE table_schema = 'public' -- Change this if needed
              AND table_type = 'BASE TABLE'
    LOOP
        EXECUTE format('ALTER TABLE %I DISABLE TRIGGER ALL', r.table_name);
    END LOOP;
END $$;


--Re-enable All Constraints
DO $$
DECLARE
    r RECORD;
BEGIN
    FOR r IN SELECT table_name
              FROM information_schema.tables
              WHERE table_schema = 'public' -- Change this if needed
              AND table_type = 'BASE TABLE'
    LOOP
        EXECUTE format('ALTER TABLE %I ENABLE TRIGGER ALL', r.table_name);
    END LOOP;
END $$;