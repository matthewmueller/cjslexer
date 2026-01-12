# cjslexer

**⚠️ Deprecated in favor of: https://github.com/matthewmueller/cjs**

A port of the C implementation of [cjs-module-lexer](https://github.com/nodejs/cjs-module-lexer) to pure Go.

Intended to make it easier to convert CommonJS modules like React.js to ESM, so you can do things like:

```js
import { Children, Fragment } from "react"
```

## Installation

```bash
go get github.com/matthewmueller/cjslexer
```

## Usage

```go
func ExampleParse() {
	result, err := cjslexer.Parse(`
		const foo = 1
		exports.bar = 2
		module.exports.baz = 3
		Object.defineProperty(exports, 'boz', {
			enumerable: true,
			get: function () {
				return q.p;
			}
		});
	`)
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Exports)
	// Output: [bar baz boz]
}
```

## License

MIT
