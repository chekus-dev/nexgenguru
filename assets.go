package main

import "embed"

//go:embed templates static
var appAssets embed.FS
