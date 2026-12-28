# terraform-provider-oxtle

Manage [Oxtle](https://oxtle.com) monitors, status pages, maintenance windows and on-call schedules with Terraform.

## Use

Create an API key in Oxtle with the scopes you need: `monitors:read`, `monitors:write`, `config:read`, `config:write`. Then:

```sh
export OXTLE_API_KEY=...
```

See [examples/basic](examples/basic/main.tf) and [docs](docs/index.md). Existing items can be imported by id:

```sh
terraform import oxtle_monitor.site <id>
```

## Run it before it is on the Terraform Registry

```sh
go build
cat > dev.tfrc <<EOT
provider_installation {
  dev_overrides { "SASNemesis3/oxtle" = "$PWD" }
  direct {}
}
EOT
TF_CLI_CONFIG_FILE=$PWD/dev.tfrc terraform -chdir=examples/basic plan
```

## Test

```sh
TF_ACC=1 go test ./...
```

The tests run real Terraform against a stand-in API. They do not touch your account.
