package bindings

import (
	"bufio"

	"github.com/titpetric/phpscript/runner"
	"github.com/titpetric/phpscript/stdlib/go/gobind"
)

func init() {
	runner.RegisterNamespace(gobind.Namespace("bufio"), func(rt *runner.Runtime) {
		gobind.For("bufio").
			// Runtime\Go\Bufio\NewReader returns a buffered reader wrapping $rd.
			Bind("NewReader", bufio.NewReader).
			// Runtime\Go\Bufio\NewReaderSize returns a buffered reader of at least $size wrapping $rd.
			Bind("NewReaderSize", bufio.NewReaderSize).
			// Runtime\Go\Bufio\NewWriter returns a buffered writer wrapping $wr.
			Bind("NewWriter", bufio.NewWriter).
			// Runtime\Go\Bufio\NewWriterSize returns a buffered writer of at least $size wrapping $wr.
			Bind("NewWriterSize", bufio.NewWriterSize).
			// Runtime\Go\Bufio\NewScanner returns a scanner reading tokens from $r.
			Bind("NewScanner", bufio.NewScanner).
			// Runtime\Go\Bufio\NewReadWriter returns a reader-writer using $rd and $wr.
			Bind("NewReadWriter", bufio.NewReadWriter).
			// Runtime\Go\Bufio\MaxScanTokenSize is the largest token a Scanner may return.
			Bind("MaxScanTokenSize", bufio.MaxScanTokenSize).
			// Runtime\Go\Bufio\ErrInvalidUnreadByte reports an invalid UnreadByte.
			Bind("ErrInvalidUnreadByte", bufio.ErrInvalidUnreadByte).
			// Runtime\Go\Bufio\ErrInvalidUnreadRune reports an invalid UnreadRune.
			Bind("ErrInvalidUnreadRune", bufio.ErrInvalidUnreadRune).
			// Runtime\Go\Bufio\ErrBufferFull reports a full buffer during a peek.
			Bind("ErrBufferFull", bufio.ErrBufferFull).
			// Runtime\Go\Bufio\ErrNegativeCount reports a negative count.
			Bind("ErrNegativeCount", bufio.ErrNegativeCount).
			// Runtime\Go\Bufio\ErrTooLong reports a token longer than the buffer.
			Bind("ErrTooLong", bufio.ErrTooLong).
			Register(rt)
	})
}
