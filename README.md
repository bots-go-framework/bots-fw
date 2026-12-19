# 🏋️ Strongo [Bots Go Framework](https://github.com/bots-go-framework)

A [Go language](https://golang.org/) framework to develop bots for messengers.

Developed & shared by [Sneat-co](https://github.com/sneat-co) & [Strongo](https://github.com/strongo) teams.

**Reasons to use**:

* Same code can work across different messenger (_Telegram, Facebook Messenger, Viber, Skype, Line, Kik, WeChat, etc._)
* You can tune your code to a specific messenger's UX.
* i18n & l10n support (_multilingual_)
* Can be hosted in cloud or just as a standard Go HTTP server. Supports [AppEngine](https://cloud.google.com/appengine/)
  standard environment.
* It's fast

<!-- dev-approach:v1 -->
## Our approach to development

We build with our own tooling:

- **[SpecScore](https://specscore.org)** — specify requirements as `SpecScore.md` artifacts
- **[SpecStudio](https://specscore.studio)** — author & manage specs across their lifecycle
- **[inGitDB](https://ingitdb.com)** — store structured data in Git where applicable
- **[cover100.dev](https://cover100.dev)** — drive toward 100% test coverage
- **[DataTug](https://datatug.io)** — query & explore data
<!-- /dev-approach -->

## ♺ Continuous Integration

[![Build and Test](https://github.com/bots-go-framework/bots-fw/actions/workflows/go.yml/badge.svg)](https://github.com/bots-go-framework/bots-fw/actions/workflows/go.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/bots-go-framework/bots-fw?cache=1)](https://goreportcard.com/report/github.com/bots-go-framework/bots-fw)
[![GoDoc](https://godoc.org/github.com/bots-go-framework/bots-fw?status.svg)](https://godoc.org/github.com/bots-go-framework/bots-fw)
[![Coverage Status](https://coveralls.io/repos/github/bots-go-framework/bots-fw/badge.svg?branch=main)](https://coveralls.io/github/bots-go-framework/bots-fw?branch=main) - [help with code coverage](https://github.com/bots-go-framework/bots-fw/issues/64)
needed.

## 🍿 Usage

	func InitBot(httpRouter HttpRouter, botHost bots.BotHost, appContext common.DebtsTrackerAppContext) {
	
		driver := bots.NewBotDriver( // Orchestrate requests to appropriate handlers
			bots.AnalyticsSettings{GaTrackingID: common.GA_TRACKING_ID}, // TODO: Refactor to list of analytics providers
			appContext,                                       // Holds User entity kind name, translator, etc.
			botHost,                                          // Defines how to create context.Context, HttpClient, DB, etc...
			"Please report any issues to @DebtsTrackerGroup", // Is it wrong place? Router has similar.
		)
	
		driver.RegisterWebhookHandlers(httpRouter, "/bot",
			telegram.NewTelegramWebhookHandler(
				telegramBotsWithRouter, // Maps of bots by code, language, token, etc...
				newTranslator, // Creates translator that gets a context.Context (for logging purpose)
			),
			viber.NewViberWebhookHandler(
				viber.Bots,
				newTranslator,
			),
			fbm.NewFbmWebhookHandler(
				fbm.Bots,
				newTranslator,
			),
		)
	}

### Published command ordering

Bot profiles can preserve their declared command order, sort all commands
alphabetically, or pin important commands above an alphabetical remainder:

```go
translations := botsfw.BotTranslations{
	Commands: []botsfw.BotCommand{
		{Command: "find", Description: "Find something"},
		{Command: "sports", Description: "Open sports"},
		{Command: "main", Description: "Open the main menu"},
	},
}
profile := botsfw.NewBotProfile(
	"profile_id",
	router,
	newBotChatData,
	newBotUserData,
	defaultLocale,
	supportedLocales,
	translations,
	botsfw.WithPublishedCommandOrder(
		botsfw.BotCommandOrderPinnedThenAlphabetical,
		"main",
		"sports",
	),
)
```

Pinned command codes are required configuration: every pinned code must occur
exactly once in `Commands`. Invalid profile configuration fails fast instead of
silently publishing a missing or duplicated command.

## 🤖 Sample bots built with Strongo Bots Framework

The best way to learn is to see examples of usage. Here is few:

* ⚫⚪ [**Reversi** game](https://github.com/prizarena/reversi) - open source game. (
  *Telegram: [@ReversiGameBot](https://t.me/ReversiGameBot)*)
* ✖️⭕ [**Bidding Tic-Tac-Toe**](https://github.com/prizarena/bidding-tictactoe) - open source game. (
  *Telegram: [@BiddingTicTacToeBot](https://t.me/BiddingTicTacToeBot)*)
* 📃✂️ [**Rock-Paper-Scissors**](https://github.com/prizarena/rock-paper-scissors) - open source game. (
  *Telegram: [@playRockPaperScissorsBot](https://t.me/playRockPaperScissorsBot)*)
* 💸📝 [**Debtus.app**](http://debtus.app/) — a bot & a reminder service that helps to track your debts & credits.
  Sends automated reminders to you & your debtors (_in messenger, email, SMS_).

We would be happy to place a link to your example / bot that is implemented using this framework.

## 📦 Go API libraries used by the framework to talk to messengers

You can use any Bot API library by implementing couple of simple interface but the framework comes with few buildins:

* [bots-go-framework/bots-api-telegram](https://github.com/bots-go-framework/bots-api-telegram) - Go library for [*
  *Telegram** Bot API](https://core.telegram.org/bots/api)
* [bots-go-framework/bots-api-fbm](https://github.com/bots-go-framework/bots-api-fbm) - Go library for [**Facebook
  Messenger** Bot API](https://developers.facebook.com/docs/messenger-platform)
* [bots-go-framework/bots-api-viber](https://github.com/bots-go-framework/bots-api-viber) - Go library for [**Viber
  ** Bot API](https://developers.viber.com/)

## 📦 Other Go libraries used by the bot framework

* [strongo/gamp](https://github.com/strongo/gamp) - Golang buffered client for Google Analytics (GA) Measurement
  Protocol

## [Can I use &mdash; features cross-table for bot messenger APIs](can-i-use-bots-api.md)

We are building a [cross-table of features](can-i-use-bots-api.md) supported by different bot APIs.

## Persistence

`bots-fw` is persistence-neutral. Inject a `botsfwstore.StateStore` into each
`BotSettings`; DALgo applications should use the optional
[`bots-fw-store-dalgo`](https://github.com/bots-go-framework/bots-fw-store-dalgo) adapter. The full architecture
and code migration guide are in [PERSISTENCE.md](PERSISTENCE.md).

## 🫂 Contributors

* [Alexander Trakhimenok](https://ie.linkedin.com/in/alexandertrakhimenok)

## 📰 Press

There are no articles about the Strongo Bots Framework just yet. Send us a link if you find such.

## 📜 [License](https://github.com/strongo/bots-framework/blob/master/LICENSE)

Licensed under Apache 2.0 license
