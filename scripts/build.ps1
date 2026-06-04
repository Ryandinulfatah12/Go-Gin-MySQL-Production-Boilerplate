$ErrorActionPreference = "Stop"

$AppName = if ($env:APP_NAME) { $env:APP_NAME } else { "gin-mysql-api" }

New-Item -ItemType Directory -Force -Path dist | Out-Null

$env:CGO_ENABLED = "0"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -trimpath -ldflags "-s -w" -o "dist/$AppName-windows-amd64.exe" ./cmd/api

$env:GOOS = "linux"
go build -trimpath -ldflags "-s -w" -o "dist/$AppName-linux-amd64" ./cmd/api

