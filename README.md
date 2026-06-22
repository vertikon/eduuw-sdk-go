# eduuw SDK — Go

WhatsApp Business API client for [eduuw](https://dashboard.eduuw.com.br). Core messaging: messages, templates, broadcasts, contacts. Stdlib only.

## Install

```bash
go get github.com/vertikon/eduuw-sdk-go
```

## Quickstart

```go
package main

import (
    "context"
    "os"

    eduuw "github.com/vertikon/eduuw-sdk-go"
)

func main() {
    c := eduuw.NewClient(os.Getenv("EDUUE_API_KEY"), eduuw.WithTenantID(os.Getenv("TENANT_ID")))
    ctx := context.Background()

    // Free-form text (needs an open 24h window)
    c.Messages.SendText(ctx, "5585992009999", "Olá!")

    // Approved template (starts a conversation)
    c.Messages.SendTemplate(ctx, "5585992009999", "confirmacao_matricula", "pt_BR", map[string]string{"1": "João", "2": "Enfermagem"})

    // Templates / broadcasts / contacts
    c.Templates.List(ctx)
    c.Contacts.Upsert(ctx, []eduuw.Contact{{Phone: "5585992009999", Name: "João", Tags: []string{"leads"}}})
}
```

## Auth

`NewClient(apiKey, WithTenantID(...))` — `apiKey` → `X-API-Key`, tenant → `X-Tenant-ID`. Base URL defaults to `https://api.eduue.com.br/ext/v1/whatsapp` (override with `WithBaseURL`).

Errors are `*eduuw.APIError` with `.Status` and `.Message`.

## License

MIT © Vertikon / eduuw
