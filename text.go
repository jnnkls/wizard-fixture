package main

import "golang.org/x/text/encoding/unicode"

// decoder uses golang.org/x/text v0.3.0, which has known vulnerabilities (fixture for WIZ-16).
var decoder = unicode.UTF16(unicode.BigEndian, unicode.UseBOM).NewDecoder()
