$ErrorActionPreference = 'Stop'
Set-Location "$PSScriptRoot\backend"
go run .\cmd\api
