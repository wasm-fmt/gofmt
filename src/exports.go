package main

import bridge "github.com/wasm-fmt/bridge/fdk-go"

func init() {
	bridge.Export(bridge.NewEngine(gofmtFormatter{}))
}

func main() {}
