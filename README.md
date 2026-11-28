# Sisyphus

Sisyphus runs Go ETL batches defined in a PostgreSQL metadata database.

```sh
make build
bin/sisyphus <batch-code>
```

Set `METADATA_HOST`, `METADATA_PORT`, `METADATA_NAME`, `METADATA_USER`, and
`METADATA_PASSWORD` for the control database. The CLI loads the batch
configuration once per invocation and uses the same configuration for retries.

## PostgreSQL Bronze modules

Expose the following fields in `dp_monitor.v_Config_BatchModuleParameters`
alongside the existing batch, layer, module, and priority fields.

| Field | Value |
| --- | --- |
| `module_source_system` | `PostgreSQL` for a module in `BRONZE_LAYER` |
| `postgres_secret_path` | Source connection secret path relative to the OpenBao KV v2 mount |
| `postgres_query` | A read query whose result PostgreSQL can export with `COPY TO STDOUT` |
| `minio_bucket` | An existing destination bucket |
| `minio_object_key` | Full destination object key, for example `bronze/orders.csv` |

For existing rows where the source field is absent or blank, the CLI defaults to CSV.

Set `OPENBAO_ADDR`, `OPENBAO_ROLE_ID`, and `OPENBAO_SECRET_ID`. The AppRole
must be enabled at `auth/approle` and have read access to the module's KV v2
secret. Set `OPENBAO_KV_MOUNT` if the mount differs from `secret`. The CLI
uses one AppRole token per invocation, so its TTL must cover the batch.
The secret must contain string fields `host`, `port`, `dbname`, `username`,
and `password`. The optional `sslmode` defaults to `verify-full`. Use a
source role with read access to the required data.

Set `MINIO_ENDPOINT` (host and optional port), `MINIO_ACCESS_KEY`, and
`MINIO_SECRET_KEY`. TLS is enabled by default and can be disabled with
`MINIO_USE_SSL=false`. The credentials need permission to upload to the
configured bucket, including multipart uploads.

Each PostgreSQL module streams its source rows to MinIO as CSV with a header.
Use a distinct object key for each module that runs concurrently. A successful
rerun writes to the same configured key.
