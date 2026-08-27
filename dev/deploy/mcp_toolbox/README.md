# MCP Toolbox for DBs Development Tools

Contains scripts and sample data for working with MCP in Endeavor using [MCP Toolbox for DBs](https://googleapis.github.io/genai-toolbox/getting-started/introduction/).

## Read/Write Access Warning

**The developer configs and docker compose setup for running locally might allow an LLM to wreck the data in the configured MCP sources and are not guaranteed to be read-only!**

## Configs

The following configs are currently present in the `dev/deploy/mcp_toolbox/config/` folder and will be loaded when the MCP toolbox server is loaded with docker compose:

* Endeavor app postgres database access
* NWS HTTP Weather API (ensure it's not used too much so as to not become throttled)
* "Noir Hawk" generated cyber security data for MongoDB (see "Generated Data" below)
* "Floormart" generated physical goods store data for Postgres (see "Generated Data" below)

## Toolbox UI

MCP Toolbox is configured on the dev docker compose to have a UI available at [http://127.0.0.1:5000/ui](http://127.0.0.1:5000/ui) where you can go and test the tools without an LLM.

## MCP Client Connection

The MCP Toolbox for DBs documentation has directions on how to [connect using an MCP client](https://googleapis.github.io/genai-toolbox/how-to/connect_via_mcp/).
The URL for the toolbox MCP server in the dev docker compose is `http://127.0.0.1:5000/mcp`.

The configuration also exposes named toolsets for the two generated databases
and the National Weather Service tools:

* `http://127.0.0.1:5000/mcp/nws`
* `http://127.0.0.1:5000/mcp/floormart`
* `http://127.0.0.1:5000/mcp/noir-hawk`

The base `/mcp` endpoint continues to expose all configured tools. Use a named
toolset endpoint when an MCP client should see only one tool collection.

Here is an example of how a config JSON might be setup:

```json
{
  "mcpServers": {
    "toolbox": {
      "type": "http",
      "url": "http://127.0.0.1:5000/mcp",
    }
  }
}
```

## Generated Data

The following are data sets created with the Python `faker` library:

* "Noir Hawk" sample data for MongoDB - a set of fake document data in JSONL format with 5 types of cybersecurity document data
* "Floormart" sample data for Postgres - a set of fake relational data in SQL format with 5 tables for a business that sells a physical stock of goods

### mcp-seed container

If you start the local stack with `docker compose up --build` or run `docker compose build` then the `mcp-seed` service inside the `docker-compose.yaml` file will do the loading of data automatically for you. The `mcp-toolbox` service depends on the `mcp-seed` service, but if you find that `mcp-toolbox` fails to load properly, simply restart the stack once the `mcp-seed` service completes the first time.

If this does not work, then the section "Generation and Loading Scripts" details how to load it manually.

### Generation and Loading Scripts

A set of data is already provided as `FOLDER/pregen.ext` (where `.ext` is the extension for that data type) which can be loaded with the sample databases and sample MCP configurations for those database and other sources.
This data must be loaded by hand into the databases once before attempting to use the MCP Toolbox tools.

Setup the virtual environment for all generation/loading scripts (perform this only once unless the `.venv` folder is deleted):

1) Start inside the data folder: `cd dev/deploy/mcp_toolbox/data`
2) Create a virtual environment: `python -m venv .venv`
3) Activate the venv: `source .venv/bin/activate`
4) Install requirements into the venv: `pip install -r requirements.txt`

To load the data (perform this only once unless the data volumes are deleted for these databases):

1) Start docker compose (detached) from the Endeavor folder: `docker compose up -d`
2) Start inside the data folder: `cd dev/deploy/mcp_toolbox/data`
3) Activate the venv: `source .venv/bin/activate`
4) Run the `load.py` python script for the data you'd like to load (each folder has a pregenerated data source that may be utilized): `FOLDER/load.py FOLDER/input.ext`
5) If there were no errors, the data should be loaded

To generate new data (this is *completely optional* and *not recommended*):

1) Start inside the data folder: `cd dev/deploy/mcp_toolbox/data`
2) Activate the venv: `source .venv/bin/activate`
3) Run the `generate.py` python script for the data you'd like to generate, which will generate an output file with the new data: `python FOLDER/generate.py FOLDER/output.ext`
4) If there were no errors, the data should be in the `FOLDER/output.ext` file
