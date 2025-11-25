# Sample data for working with MCP

Contains scripts and sample data for working with MCP in Endeavor.

## Read/Write Access Warning

**The developer configs and docker compose setup for running locally might allow an LLM to wreck the data in the configured MCP sources and are not guaranteed to be read-only!**

## MCP Toolbox for DBs

For development and staging we are using [MCP Toolbox for DBs](https://googleapis.github.io/genai-toolbox/getting-started/introduction/) by Google.

### Configs

The following configs are currently present in the `dev/mcp_toolbox/config/` folder and will be loaded when the MCP toolbox server is loaded with docker compose:

* Endeavor app postgres database access
* NWS HTTP Weather API (ensure it's not used too much so as to not become throttled)
* "Noir Hawk" generated cyber security data for MongoDB
* "Floormart" generated physical goods store data for Postgres

## Generated data sets

The following are data sets created with the Python `faker` library:

* "Noir Hawk" sample data for MongoDB - a set of fake document data in JSONL format with 5 types of cybersecurity document data
* "Floormart" sample data for Postgres - a set of fake relational data in SQL format with 5 tables for a business that sells a physical stock of goods

### Generation and loading scripts

A set of data is already provided as `FOLDER/pregen.ext` (where `.ext` is the extension for that data type) which will be loaded with the sample databases and sample MCP configurations for those database and other sources.

If you wish to generate new data, you can run the commands below to do so, however this is *completely optional* and *not reccommended*:

1) Start inside the data folder: `cd dev/mcp_toolbox/data`
1) Create a virtual environment: `python -m venv .venv`
1) Activate the venv: `source .venv/bin/activate`
1) Install requirements into the venv: `pip install -r requirements.txt`
1) Run the `FOLDER/generate.py` python script for the data you'd like to generate, which will generate an `FOLDER/output.ext` file with the new data: `python FOLDER/generate.py`
1) You can replace the pregenerated data with the new data so that it is loaded into the server in the docker compose file: `mv FOLDER/pregen.ext FOLDER/pregen.ext.old && mv FOLDER/output.ext FOLDER/pregen.ext`
1) The `FOLDER/load.py` script will load the `FOLDER/pregen.ext` file data for the given data type into a server for that data type from the docker compose; for example it might load a `.sql` file into a Postgres or a SQLite database or might load a `.jsonl` into a MongoDB database.
