package apk

import (
	"compress/flate"
	"io"
)

// newFlateWriter returns a *flate.Writer with the default compression level.
// Kept in a separate file so zipalign.go stays readable.
func newFlateWriter(w io.Writer) *flate.Writer {
	fw, err := flate.NewWriter(w, flate.DefaultCompression)
	if err != nil {
		panic(err)
	}
	return fw
}
