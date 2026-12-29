# terraform-provider-oxtle

Manage [Oxtle](https://oxtle.com) monitors, status pages, maintenance windows and on-call schedules with Terraform.

## Use

Install it from the [Terraform Registry](https://registry.terraform.io/providers/SASNemesis3/oxtle/latest):

```terraform
terraform {
  required_providers {
    oxtle = { source = "SASNemesis3/oxtle" }
  }
}
```

Create an API key in Oxtle with the scopes you need: `monitors:read`, `monitors:write`, `config:read`, `config:write`. Then:

```sh
export OXTLE_API_KEY=...
```

See [examples/basic](examples/basic/main.tf) and [docs](docs/index.md). Existing items can be imported by id:

```sh
terraform import oxtle_monitor.site <id>
```

## Test

```sh
TF_ACC=1 go test ./...
```

The tests run real Terraform against a stand-in API. They do not touch your account.

## Release

Publish a GitHub release with a new `v` tag, for example `v0.1.1`. The Release workflow signs the files and the Registry picks them up.
