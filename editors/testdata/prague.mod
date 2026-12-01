// One of every prague.mod form; open it after changing a grammar.
module github.com/acme/bo

prague 1

publish (
	schemas/platform
	schemas/settings
)

publish schemas/legal

require github.com/acme/currency/schemas v1.2.0 generate=used

require (
	github.com/acme/shared/schemas schemas/v0.3.0-rc.1 // a prefixed tag
	git.example.com/team/shared.git/core main generate=all
)

replace github.com/acme/currency/schemas => ../currency/schemas
