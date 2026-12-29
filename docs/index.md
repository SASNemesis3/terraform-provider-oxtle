# Oxtle provider

```terraform
terraform {
  required_providers {
    oxtle = { source = "SASNemesis3/oxtle" }
  }
}

provider "oxtle" {}
```

Create an API key in Oxtle under Settings, API keys. It needs `monitors:read` and `monitors:write`, plus `config:read` and `config:write` for status pages, maintenance windows and on-call.

| Argument | Description |
| --- | --- |
| `api_key` | API key. Defaults to `OXTLE_API_KEY`. |
| `url` | Defaults to `OXTLE_URL`, then `https://oxtle.app`. |
