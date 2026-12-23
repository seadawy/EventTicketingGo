## Run Migrations 
```bash

podman run --rm \
  --network host \
  -v "$PWD/migrations:/migrations:Z" \
  migrate/migrate \
  -path=/migrations/ \
  -database "{database_connection}" \
  {up/down} {version}
```

### Example
```bash

podman run --rm \
  --network host \
  -v "$PWD/migrations:/migrations:Z" \
  migrate/migrate \
  -path=/migrations/ \
  -database "postgres://app:password@localhost:5432/app?sslmode=disable" \
  up

```