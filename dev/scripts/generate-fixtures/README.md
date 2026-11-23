# Generate Fixtures

`generate-fixtures` generates JSON fixtures for API testing.

## Run

```
ENDEAVOR_FIXTURES_PATH=./tmp/fixtures go run ./dev/scripts/generate-fixtures
```

This generates JSON fixtures under the specified path and outputs the generated environment variables for fixtures injection. This is intended to be used with the ENDEAVOR_FIXTURES configuration on the Endeavor server and are only available at the API endpoints if there is code reading them from the file system.

```
Fixtures generated successfully
ENDEAVOR_FIXTURES_USAGE_METRICS=tmp/fixtures/usage.json
ENDEAVOR_FIXTURES_USAGE_ACTIVITY=tmp/fixtures/activities.json
```