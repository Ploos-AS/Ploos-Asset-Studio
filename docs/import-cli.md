# Local import

Run `ploos-asset-studio import --data ./private-data --id BSW-00001 --title 'Golf mascot' --brand Backswing --source ai-generated --tool ChatGPT ./golf.png`.

The data directory and its ancestors must be trusted, with no untrusted concurrent writers. The command stores original bytes and creates a root manifest, then prints JSON. Duplicate IDs are rejected. A failed metadata insert can leave an unreferenced blob; do not delete it automatically because other assets may share it. Recovery, prevalidation, derivative append, CLI integration tests, persistent image dimensions and runtime server wiring are follow-up work. Import does not approve commercial use.
