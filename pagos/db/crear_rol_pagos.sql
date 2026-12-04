\set ON_ERROR_STOP on
\getenv pagos_api_password DB_PAGOS_API_PASSWORD
SELECT format('CREATE ROLE lealcaf_pagos LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD %L', :'pagos_api_password')
WHERE NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'lealcaf_pagos')
\gexec
SELECT format('REVOKE ALL ON DATABASE %I FROM PUBLIC', current_database())
\gexec
SELECT format('GRANT CONNECT ON DATABASE %I TO lealcaf_pagos', current_database())
\gexec
REVOKE ALL ON SCHEMA public FROM PUBLIC;
GRANT USAGE ON SCHEMA public TO lealcaf_pagos;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT ON TABLES TO lealcaf_pagos;