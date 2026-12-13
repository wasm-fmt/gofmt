[![Test](https://github.com/wasm-fmt/gofmt/actions/workflows/test.yml/badge.svg)](https://github.com/wasm-fmt/gofmt/actions/workflows/test.yml)

# gofmt for WebAssembly

Format Go source with Go's `go/format` package.
Use the JavaScript API or [load the component](#component-hosts) in a host such as Wasmtime.

## Install

[![npm](https://img.shields.io/npm/v/@wasm-fmt/gofmt?color=00ADD8)](https://www.npmjs.com/package/@wasm-fmt/gofmt)

```bash
npm install @wasm-fmt/gofmt
```

[![jsr.io](https://jsr.io/badges/@fmt/gofmt?color=00ADD8)](https://jsr.io/@fmt/gofmt)

```bash
npx jsr add @fmt/gofmt
```

## Usage

### Node.js, Deno and Bun

```javascript
import { format } from "@wasm-fmt/gofmt";

const source = `
package main
import "fmt"
func main(){fmt.Println("Hello, 世界")
}
`;

const formatted = format(source);
console.log(formatted);
```

`format` accepts an optional path, as in `format(source, "main.go")`. The path does not affect the output.

### Web

Call `init()` once before formatting. It fetches `gofmt.wasm` relative to the web module.

```javascript
import init, { format } from "@wasm-fmt/gofmt/web";

await init();

const source = `
package main
import "fmt"
func main(){fmt.Println("Hello, 世界")
}
`;

const formatted = format(source);
console.log(formatted);
```

### Vite

```javascript
import init, { format } from "@wasm-fmt/gofmt/vite";

await init();
console.log(format("package main\nfunc main(){}\n"));
```

## npm entry points

- `.` selects `./node` for Node.js and Bun, `./bundler` for Deno and Webpack, and `./esm` by default.
- `./node` loads the core from disk on import.
- `./esm` and `./bundler` require support for Wasm source phase imports (`import source`).
- `./web` and `./vite` expose `init()` and `initSync(bytesOrModule)`.
- `./factory` exports `createFormatter(bytesOrModule)` to create an independent instance from the core Wasm.
- `./wasm` resolves to `gofmt.wasm`, the core used by the JavaScript bindings.
- `./component` resolves to `gofmt.component.wasm` for Component Model hosts.

JSR exposes `@fmt/gofmt` and its `/node`, `/esm`, `/bundler`, `/web` and `/factory` subpaths.

## Component hosts

Choose a [GitHub release](https://github.com/wasm-fmt/gofmt/releases) that includes `gofmt.component.wasm`
or extract `package/gofmt.component.wasm` from the npm tarball.
Load this file directly in Wasmtime. It embeds `gofmt.wasm` and runs without Node.js.

The component implements the [Bridge `plugin` world](https://github.com/wasm-fmt/bridge/blob/v0.2.1/wit/bridge.wit)
from `wasm-fmt:bridge@0.2.0` and requires no host imports.

Pass the Go source to `formatter.format` with `filename`, `config` and `ranges` set to `none`.
gofmt formats the entire input and has no configuration options.

## Build from source

Install Node.js (see `.node-version`), Rust with Cargo, and the Go and TinyGo versions in `.mise.toml`.
If TinyGo cannot find `wasm-opt`, install Binaryen and set `WASMOPT` to the path of `wasm-opt`.
Run these commands from the repository root to build both Wasm files and regenerate the JS bindings.

```sh
npm install --ignore-scripts --no-package-lock
version=$(node -p 'require("./package.json").devDependencies["@wasm-fmt/bindgen"]')
cargo install wasm-fmt-component --locked --version "$version"
npm run build
npm run test:node
```
