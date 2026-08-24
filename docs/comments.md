- Used GoLang as backend for reading and serving sample JSON data
	- Could have used chi router middleware but turns out things have changed :)
- Initially used Claude Code in GoLand then ran out of credits (damn you JetBrains)
	- Switched to using Claude Code independently of IDE for edits
- Could have used SQLite to import .json data and use SQL queries against database instead
	- Decided to keep it simple and within time limit of 2-3 hours
	- Used arrays and maps to reference data across files
- Given more time would have front-end dashboard for showing each vehicle on map with corresponding details
  - Listing all workflows in a table and drilling down to tasks and available vehicles for particular workflow
  - Adding an interactive map view for each vehicle with corresponding drilldown details for current status, telemetry etc

Have built a TypeScript front-end previously for a simple todo app here:
https://github.com/maceage/golang-todo-app/tree/typescript-front-end