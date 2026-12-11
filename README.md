# camunda-h2-to-postgresql

Go tool that converts a Camunda H2 database SQL dump into a script PostgreSQL can import.

It strips H2-only statements (`CREATE TABLE`, `ALTER TABLE`, `CREATE INDEX`, `CREATE ALIAS`, `CREATE USER`),
removes quoting and the `PUBLIC` schema prefix, and maps types (`BINARY LARGE OBJECT`/`VARBINARY` → `BYTEA`,
`X'..'` hex literals → `E'\\x..'`). Statements are processed in parallel and written back in their original order.
The target schema is expected to already exist (created by Camunda's own PostgreSQL DDL).

## Requirements

- Go 1.21+
- Java (`backup-command.sh` downloads and verifies the [H2 jar](https://repo1.maven.org/maven2/com/h2database/h2/2.1.210/h2-2.1.210.jar); use the H2 version matching your Camunda)
- PostgreSQL with the Camunda schema created

## Usage

1. Dump the H2 database (see `backup-command.sh`):

   ```sh
   java -cp h2-2.1.210.jar org.h2.tools.Script \
     -url jdbc:h2:/path/to/camunda-h2-default/process-engine \
     -user sa -password sa -script backup.sql -options columns
   ```

2. Convert it:

   ```sh
   go build -o camundaH2ToPostgres .
   ./camundaH2ToPostgres --input backup.sql --output camunda-postgres.sql
   ```

3. In PostgreSQL:
   - Create `SYSTEM_COMBINE_BLOB` from `func_system_combine_blob.sql` (rebuilds H2 LOBs from `SYSTEM_LOB_STREAM`).
   - Disable triggers/constraints with the first block of `disableConstraints.sql`.
   - Run `camunda-postgres.sql`.
   - Re-enable constraints with the second block of `disableConstraints.sql`.

## Notes

- Back up both databases before migrating. Test on a copy first.
- Dumps and `*.mv.db` files are git-ignored on purpose: they contain process data.

## License

[MIT](LICENSE)
