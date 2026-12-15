package media

import "testing"

func TestUnsafeSVG(t *testing.T) {
	cases := map[string]bool{
		`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0"/></svg>`:                                   false,
		`<svg xmlns="http://www.w3.org/2000/svg"><defs><linearGradient id="a"/></defs><use href="#a"/></svg>`: false,
		`<svg xmlns:xlink="http://www.w3.org/1999/xlink"><image xlink:href="data:image/png;base64,AAAA"/></svg>`: false,
		`<svg><script>alert(1)</script></svg>`:                                                              true,
		`<svg onload="alert(1)"></svg>`:                                                                     true,
		`<svg><a href="javascript:alert(1)"><text>x</text></a></svg>`:                                       true,
		`<svg><image href="https://evil.test/x.png"/></svg>`:                                                true,
		`<svg><foreignObject><div/></foreignObject></svg>`:                                                  true,
		`<svg><image href="data:image/svg+xml;base64,AAAA"/></svg>`:                                         true,
		`not an svg at all`:                                                                                 true,
	}
	for in, bad := range cases {
		if got := unsafeSVG([]byte(in)) != ""; got != bad {
			t.Errorf("%q: unsafe=%v want %v", in, got, bad)
		}
	}
}
