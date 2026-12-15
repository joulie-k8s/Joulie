// Package fsname maps sysfs names, which contain ':' (intel-rapl:0:0,
// 0000:c1:00.0), to names that are valid file names on Windows and back.
// Fixture trees store the encoded form; everything else keeps the sysfs name.
package fsname

import "strings"

var (
	encoder = strings.NewReplacer("%", "%25", ":", "%3A")
	decoder = strings.NewReplacer("%3A", ":", "%3a", ":", "%25", "%")
)

// Encode percent-encodes '%' and ':' in name, so intel-rapl:0:0 becomes
// intel-rapl%3A0%3A0. Decode(Encode(s)) == s for every s. It works on a path
// as well, since '/' is left alone.
func Encode(name string) string { return encoder.Replace(name) }

// Decode reverses Encode.
func Decode(name string) string { return decoder.Replace(name) }
