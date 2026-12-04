\set ON_ERROR_STOP on
\getenv cola_password DB_COLA_PASSWORD
SELECT format('CREATE ROLE lealcaf_cola LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD %L', :'cola_password')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'lealcaf_cola')
\gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO lealcaf_cola', current_database())
\gexec