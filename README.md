# Sisyphus

Sisyphus runs Go ETL batches defined in a PostgreSQL metadata database.

```sh
make build
bin/sisyphus <batch-code>
```

Set `METADATA_HOST`, `METADATA_PORT`, `METADATA_NAME`, `METADATA_USER`, and
`METADATA_PASSWORD` for the control database. The CLI loads the batch
configuration once per invocation and uses the same configuration for retries.

## Docker and Aedile

Run `make image VERSION=0.20.0` to build the local tag used by Aedile's
`etl` service. From the Aedile project, `aedile run <batch-code>` starts a
fresh job container using that tag and removes the container when it exits.

Metadata, AppRole, and MinIO credentials can also be passed via mounted
secret files. Set `METADATA_USER_FILE`, `METADATA_PASSWORD_FILE`,
`OPENBAO_ROLE_ID_FILE`, `OPENBAO_SECRET_ID_FILE`, `MINIO_ACCESS_KEY_FILE`, or
`MINIO_SECRET_KEY_FILE` to the path inside the container. A direct credential environment variable takes precedence.

## Bronze modules

Expose these fields in `dp_monitor.v_Config_BatchModuleParameters` alongside
the existing batch, layer, module, and priority fields. In Aedile's view, set
them as keys in `module_parameters`.

| Field | Applies to | Value |
| --- | --- | --- |
| `module_source_system` | All | `PostgreSQL`, `CSV`, or `API` in `BRONZE_LAYER`. Blank defaults to `CSV`. |
| `minio_bucket` | All | An existing destination bucket |
| `postgres_secret_path` | PostgreSQL | Source connection secret path relative to the OpenBao KV v2 mount |
| `postgres_query` | PostgreSQL | A read query whose result PostgreSQL can export with `COPY TO STDOUT` |
| `source_path` | CSV | Source location for future ingestion. The current extractor includes this value in its test CSV. |
| `target_path` | CSV | Destination prefix inside `minio_bucket`. Leave blank to write at the bucket root. |
| `api_url` | API | HTTP or HTTPS URL returning JSON from a single unauthenticated GET |

A CSV module named `orders` with `minio_bucket=bronze` and
`target_path=smoke/gapminder/` writes `smoke/gapminder/orders.csv` in the
`bronze` bucket. It writes one row with the module name, source path, bucket,
and target path. The source file is unnecessary for this test.

PostgreSQL streams CSV with a header to `<module_code>_<module_id>.csv`.
The API extractor streams a successful response as-is to
`<module_code>_<module_id>.json` and fails on non-2xx responses.
A successful retry writes to the same key.

### OpenBao for PostgreSQL sources

Set `OPENBAO_ADDR`, `OPENBAO_ROLE_ID`, and `OPENBAO_SECRET_ID`. The AppRole
must be enabled at `auth/approle` and have read access to the module's KV v2
secret. Set `OPENBAO_KV_MOUNT` if the mount differs from `secret`. The CLI
uses one AppRole token per invocation, so its TTL must cover the batch.
The secret must contain string fields `host`, `port`, `dbname`, `username`,
and `password`. The optional `sslmode` defaults to `verify-full`. Use a
source role with read access to the required data.

### MinIO for all Bronze sources

Set `MINIO_ENDPOINT` (host and optional port), `MINIO_ACCESS_KEY`, and
`MINIO_SECRET_KEY`. TLS is enabled by default and can be disabled with
`MINIO_USE_SSL=false`. The credentials need permission to upload to the
configured bucket, including multipart uploads.
