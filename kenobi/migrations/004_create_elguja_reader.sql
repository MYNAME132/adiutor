DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'elguja_reader') THEN
    CREATE ROLE elguja_reader WITH LOGIN PASSWORD 'elguja_reader';
  END IF;
END
$$;

GRANT SELECT ON memories TO elguja_reader;
