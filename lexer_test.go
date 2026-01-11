package cjslexer_test

import (
	"fmt"
	"reflect"
	"testing"

	cjslexer "github.com/matthewmueller/cjslexer"
)

func TestShebang(t *testing.T) {
	result, err := cjslexer.Parse("#!")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Exports) != 0 {
		t.Errorf("expected 0 exports, got %d", len(result.Exports))
	}

	result, err = cjslexer.Parse(`#! (  {
		exports.asdf = 'asdf';
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Exports) != 1 || result.Exports[0] != "asdf" {
		t.Errorf("expected ['asdf'], got %v", result.Exports)
	}
}

func TestModuleExports(t *testing.T) {
	result, err := cjslexer.Parse(`
		module.exports = 'asdf';
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.HasDefault {
		t.Errorf("expected HasDefault to be true")
	}
	if len(result.Exports) != 0 {
		t.Errorf("expected [], got %v", result.Exports)
	}
}

func TestModuleExportsField(t *testing.T) {
	result, err := cjslexer.Parse(`
		module.exports.asdf = 'asdf';
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.HasDefault {
		t.Errorf("expected HasDefault to be false")
	}
	if len(result.Exports) != 1 || result.Exports[0] != "asdf" {
		t.Errorf("expected ['asdf'], got %v", result.Exports)
	}
}

func TestLiteralExports(t *testing.T) {
	result, err := cjslexer.Parse(`
		module.exports = { a, b: c, d, 'e': f };
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.HasDefault {
		t.Errorf("expected HasDefault to be true")
	}
	expected := []string{"a", "b", "d", "e"}
	if !reflect.DeepEqual(result.Exports, expected) {
		t.Errorf("expected %v, got %v", expected, result.Exports)
	}
}

func TestExportsDotAssign(t *testing.T) {
	result, err := cjslexer.Parse(`
		exports.foo = 'bar';
		exports['baz'] = 'qux';
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"foo", "baz"}
	if !reflect.DeepEqual(result.Exports, expected) {
		t.Errorf("expected %v, got %v", expected, result.Exports)
	}
}

func TestModuleExportsReexportSpread(t *testing.T) {
	result, err := cjslexer.Parse(`
		module.exports = {
			...a,
			...b,
			...require('dep1'),
			c: d,
			...require('dep2'),
			name
		};
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedExports := []string{"c", "name"}
	if !reflect.DeepEqual(result.Exports, expectedExports) {
		t.Errorf("expected exports %v, got %v", expectedExports, result.Exports)
	}
	if !result.HasDefault {
		t.Errorf("expected HasDefault to be true")
	}
	expectedReexports := []string{"dep1", "dep2"}
	if !reflect.DeepEqual(result.Reexports, expectedReexports) {
		t.Errorf("expected reexports %v, got %v", expectedReexports, result.Reexports)
	}
}

func TestModuleAssign(t *testing.T) {
	result, err := cjslexer.Parse(`
		module.exports.asdf = 'asdf';
		exports = 'asdf';
		module.exports = require('./asdf');
		if (maybe)
			module.exports = require("./another");
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.HasDefault {
		t.Errorf("expected HasDefault to be true")
	}
	if len(result.Exports) != 1 || result.Exports[0] != "asdf" {
		t.Errorf("expected ['asdf'], got %v", result.Exports)
	}
	if len(result.Reexports) != 1 || result.Reexports[0] != "./another" {
		t.Errorf("expected ['./another'], got %v", result.Reexports)
	}
}

func TestIgnoreESMSyntax(t *testing.T) {
	result, err := cjslexer.Parse(`
		import 'x';
		export { x };
		exports.a = 1;
		export function x () {}
		exports["b"] = 2;
		import.meta.url
		import {
			y as z
		} from 'y';
		module.exports.c = 3;
		export {
			y as z,
			}
		module.exports.d = 3;
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"a", "b", "c", "d"}
	if !reflect.DeepEqual(result.Exports, expected) {
		t.Errorf("expected %v, got %v", expected, result.Exports)
	}
	if result.HasDefault {
		t.Errorf("expected HasDefault to be false")
	}
}

func TestDefinePropertyValue(t *testing.T) {
	result, err := cjslexer.Parse(`
		Object.defineProperty(exports, 'namedExport', { enumerable: false, value: true });
		Object.defineProperty(exports, 'namedExport', { configurable: false, value: true });
		Object.defineProperty(module.exports, 'thing', { value: true });
		Object.defineProperty(exports, "other", { enumerable: true, value: true });
		Object.defineProperty(exports, "__esModule", { value: true });
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"thing", "other", "__esModule"}
	if !reflect.DeepEqual(result.Exports, expected) {
		t.Errorf("expected %v, got %v", expected, result.Exports)
	}
}

func TestRollupBabelReexportGetter(t *testing.T) {
	result, err := cjslexer.Parse(`
		Object.defineProperty(exports, 'a', {
			enumerable: true,
			get: function () {
				return q.p;
			}
		});

		Object.defineProperty(exports, 'b', {
			enumerable: false,
			get: function () {
				return q.p;
			}
		});

		Object.defineProperty(exports, "c", {
			get: function get () {
				return q['p' ];
			}
		});

		Object.defineProperty(exports, 'd', {
			get: function () {
				return __ns.val;
			}
		});

		Object.defineProperty(exports, 'e', {
			get () {
				return external;
			}
		});
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := []string{"a", "c", "d", "e"}
	if !reflect.DeepEqual(result.Exports, expected) {
		t.Errorf("expected %v, got %v", expected, result.Exports)
	}
}

func TestTypescriptReexports(t *testing.T) {
	result, err := cjslexer.Parse(`
		"use strict";
		function __export(m) {
			for (var p in m) if (!exports.hasOwnProperty(p)) exports[p] = m[p];
		}
		Object.defineProperty(exports, "__esModule", { value: true });
		__export(require("external1"));
		tslib.__export(require("external2"));
		__exportStar(require("external3"));
		tslib1.__exportStar(require("external4"));

		"use strict";
		Object.defineProperty(exports, "__esModule", { value: true });
		var color_factory_1 = require("./color-factory");
		Object.defineProperty(exports, "colorFactory", { enumerable: true, get: function () { return color_factory_1.colorFactory; }, });
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedExports := []string{"__esModule", "colorFactory"}
	if !reflect.DeepEqual(result.Exports, expectedExports) {
		t.Errorf("expected exports %v, got %v", expectedExports, result.Exports)
	}
	expectedReexports := []string{"external1", "external2", "external3", "external4"}
	if !reflect.DeepEqual(result.Reexports, expectedReexports) {
		t.Errorf("expected reexports %v, got %v", expectedReexports, result.Reexports)
	}
}

func TestEsbuildHintStyle(t *testing.T) {
	result, err := cjslexer.Parse(`
		0 && (module.exports = {a, b, c}) && __exportStar(require('fs'));
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expectedExports := []string{"a", "b", "c"}
	if !reflect.DeepEqual(result.Exports, expectedExports) {
		t.Errorf("expected exports %v, got %v", expectedExports, result.Exports)
	}
	if len(result.Reexports) != 1 || result.Reexports[0] != "fs" {
		t.Errorf("expected reexports ['fs'], got %v", result.Reexports)
	}
}

func TestRegexpCase(t *testing.T) {
	src := `
    class Number {

    }

    /("|')(?<value>(\\\\(\\1)|[^\\1])*)?(\\1)/.exec(` + "`" + `'\\\\"\\\\'aa'` + "`" + `);

    const x = ` + "`" + `"\${label.replace(/"/g, "\\\\\\"")}"` + "`" + `
  `
	_, err := cjslexer.Parse(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRegexpDivision(t *testing.T) {
	_, err := cjslexer.Parse("const x = num / /'/.exec(l)[0].slice(1, -1)//'\"")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDivisionOperatorCase(t *testing.T) {
	_, err := cjslexer.Parse(`
		function log(r){
			if(g>=0){u[g++]=m;g>=n.logSz&&(g=0)}else{u.push(m);u.length>=n.logSz&&(g=0)}/^(DBG|TICK): /.test(r)||t.Ticker.tick(454,o.slice(0,200));
		}

		(function(n){
		})();
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSingleParseCases(t *testing.T) {
	tests := []string{
		"'asdf'",
		"/asdf/",
		"`asdf`",
		"/**/",
		"//",
	}

	for _, test := range tests {
		_, err := cjslexer.Parse(test)
		if err != nil {
			t.Errorf("unexpected error for %q: %v", test, err)
		}
	}
}

func TestPlusPlusDivision(t *testing.T) {
	_, err := cjslexer.Parse(`
		tick++/fetti;f=(1)+")";
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestReturnBracketDivision(t *testing.T) {
	_, err := cjslexer.Parse(`function variance(){return s/(a-1)}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDynamicImportMethod(t *testing.T) {
	_, err := cjslexer.Parse(`
		class A {
			import() {
			}
		}
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBracketMatching(t *testing.T) {
	_, err := cjslexer.Parse(`
		instance.extend('parseExprAtom', function (nextMethod) {
			return function () {
				function parseExprAtom(refDestructuringErrors) {
					if (this.type === tt._import) {
						return parseDynamicImport.call(this);
					}
					return c(refDestructuringErrors);
				}
			}();
		});
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestDivisionRegexAmbiguity(t *testing.T) {
	src := `
	    /as)df/; x();
	    a / 2; '  /  '
	    while (true)
	      /test'/
	    x-/a'/g
	    try {}
	    finally{}/a'/g
	    (x);{f()}/d'export { b }/g
	    ;{}/e'/g;
	    {}/f'/g
	    a / 'b' / c;
	    /a'/ - /b'/;
	    +{} /g -'/g'
	    ('a')/h -'/g'
	    if //x
	    ('a')/i'/g;
	    /asdf/ / /as'df/; // '
	    p = ` + "`" + `\${/test/ + 5}` + "`" + `;
	    /regex/ / x;
	    function m() {
	      return /*asdf8*// 5/;
	    }
  `
	_, err := cjslexer.Parse(src)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestTemplateStringExpressionAmbiguity(t *testing.T) {
	result, err := cjslexer.Parse("`$`\nimport('a');\n``\nexports.a = 'a';\n`a$b`\nexports['b'] = 'b';\n`{$}`\nexports['b'].b;")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.Exports) < 2 || result.Exports[0] != "a" || result.Exports[1] != "b" {
		t.Errorf("expected exports ['a', 'b'], got %v", result.Exports)
	}
}

func TestNonIdentifiers(t *testing.T) {
	result, err := cjslexer.Parse(`
		module.exports = { 'ab cd': foo };
		exports['not identifier'] = 'asdf';
		exports['\u{D83C}\u{DF10}'] = 1;
		exports['\u{D83C}'] = 1;
		exports['\u58b8'] = 1;
		exports['\n'] = 1;
		exports['\xFF'] = 1;
		exports['\011'] = 1;
		exports['\3z'] = 1;
		exports['\''] = 1;
		exports['@notidentifier'] = 'asdf';
		Object.defineProperty(exports, "%notidentifier", { value: x });
		Object.defineProperty(exports, 'hm🤔', { value: x });
		exports['⨉'] = 45;
		exports['α'] = 54;
		exports.package = 'STRICT RESERVED!';
		exports.var = 'RESERVED';
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []string{
		"ab cd",
		"not identifier",
		"\U0001F310", // 🌐
		"\u58B8",
		"\n",
		"\xFF",
		"\011",
		"\003z",
		"'",
		"@notidentifier",
		"%notidentifier",
		"hm🤔",
		"⨉",
		"α",
		"package",
		"var",
	}

	if len(result.Exports) != len(expected) {
		t.Errorf("expected %d exports, got %d: %v", len(expected), len(result.Exports), result.Exports)
	}
}

func TestDottedNumber(t *testing.T) {
	_, err := cjslexer.Parse(`
		const x = 5. / 10;
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMultilineStringEscapes(t *testing.T) {
	_, err := cjslexer.Parse("const str = 'data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAB4AAAAeCAYAAAA7MK6iAAAABmJLR0QA/wAAAAAzJ3zzAAAGTElEQV\\\r\n\t\tRIx+VXe1BU1xn/zjn7ugvL4sIuQnll5U0ELAQxig7WiQYz6NRHa6O206qdSXXSxs60dTK200zNY9q0dcRpMs1jkrRNWmaijCVoaU';\r\n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExportStarFailure(t *testing.T) {
	_, err := cjslexer.Parse(`__exportStar((0));`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetterOptOuts(t *testing.T) {
	result, err := cjslexer.Parse(`
		Object.defineProperty(exports, 'a', {
			enumerable: true,
			get: function () {
				return q.p;
			}
		});

		if (false) {
			Object.defineProperty(exports, 'a', {
				enumerable: false,
				get: function () {
					return dynamic();
				}
			});
		}
	`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// The second defineProperty should mark 'a' as an unsafe getter, preventing export
	if len(result.Exports) != 0 {
		t.Errorf("expected 0 exports (unsafe getter), got %v", result.Exports)
	}
}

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
