module github.com/bots-go-framework/bots-fw

go 1.27.0

toolchain go1.27.5

//replace github.com/strongo/app => ../../strongo/app
//replace github.com/strongo/i18n => ../../strongo/i18n
//replace github.com/bots-go-framework/bots-go-core => ../bots-go-core
require (
	github.com/bots-go-framework/bots-api-telegram v0.15.32
	github.com/bots-go-framework/bots-fw-store v0.14.2
	github.com/bots-go-framework/bots-go-core v0.3.11
	github.com/felixge/httpsnoop v1.1.0
	github.com/stretchr/testify v1.12.1
	github.com/strongo/analytics v0.2.16
	github.com/strongo/i18n v0.8.28
	github.com/strongo/logus v0.4.10
	github.com/strongo/validation v0.0.20
	go.uber.org/mock v0.6.0
)

require (
	github.com/strongo/slice v0.3.10 // indirect
	github.com/technoweenie/multipartstreamer v1.0.1 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
)
