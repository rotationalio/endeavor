# MCP Toolbox for DBs Development Tools

Contains scripts and sample data for working with MCP in Endeavor using [MCP Toolbox for DBs](https://googleapis.github.io/genai-toolbox/getting-started/introduction/).

## Read/Write Access Warning

**The developer configs and docker compose setup for running locally might allow an LLM to wreck the data in the configured MCP sources and are not guaranteed to be read-only!**

## Configs

The following configs are currently present in the `dev/mcp_toolbox/config/` folder and will be loaded when the MCP toolbox server is loaded with docker compose:

* Endeavor app postgres database access
* NWS HTTP Weather API (ensure it's not used too much so as to not become throttled)
* "Noir Hawk" generated cyber security data for MongoDB (see "Generated Data" below)
* "Floormart" generated physical goods store data for Postgres (see "Generated Data" below)

## Generated Data

The following are data sets created with the Python `faker` library:

* "Noir Hawk" sample data for MongoDB - a set of fake document data in JSONL format with 5 types of cybersecurity document data
* "Floormart" sample data for Postgres - a set of fake relational data in SQL format with 5 tables for a business that sells a physical stock of goods

### Generation and Loading Scripts

A set of data is already provided as `FOLDER/pregen.ext` (where `.ext` is the extension for that data type) which can be loaded with the sample databases and sample MCP configurations for those database and other sources.
This data must be loaded by hand into the databases once before attempting to use the MCP Toolbox tools.

Setup the virtual environment for all generation/loading scripts (perform this only once unless the `.venv` folder is deleted):

1) Start inside the data folder: `cd dev/mcp_toolbox/data`
1) Create a virtual environment: `python -m venv .venv`
1) Activate the venv: `source .venv/bin/activate`
1) Install requirements into the venv: `pip install -r requirements.txt`

To load the data (perform this only once unless the data volumes are deleted for these databases):

1) Start docker compose (detached) from the Endeavor folder: `docker compose up -d`
1) Start inside the data folder: `cd dev/mcp_toolbox/data`
1) Activate the venv: `source .venv/bin/activate`
1) Run the `load.py` python script for the data you'd like to load (each folder has a pregenerated data source that may be utilized): `FOLDER/load.py FOLDER/input.ext`
1) If there were no errors, the data should be loaded

(this is *completely optional* and *not reccommended*) To generate new data:

1) Start inside the data folder: `cd dev/mcp_toolbox/data`
1) Activate the venv: `source .venv/bin/activate`
1) Run the `generate.py` python script for the data you'd like to generate, which will generate an output file with the new data: `python FOLDER/generate.py FOLDER/output.ext`
1) If there were no errors, the data should be in the `FOLDER/output.ext` file
