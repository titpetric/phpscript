package gobind

import (
	"slices"
)

// LinkedPackages lists the packages a binding may bind.
func LinkedPackages() []string {
	return slices.Clone(linkedPackages())
}

func linkedPackages() []string {
	return []string{
		"bufio", "bytes", "cmp",
		"compress/flate", "compress/gzip", "compress/lzw", "compress/zlib",
		"context",
		"crypto", "crypto/aes", "crypto/cipher", "crypto/des", "crypto/ecdh",
		"crypto/ecdsa", "crypto/ed25519", "crypto/elliptic", "crypto/hkdf",
		"crypto/hmac", "crypto/hpke", "crypto/md5", "crypto/mldsa", "crypto/mlkem",
		"crypto/pbkdf2", "crypto/rand", "crypto/rc4", "crypto/rsa", "crypto/sha1",
		"crypto/sha256", "crypto/sha3", "crypto/sha512", "crypto/tls",
		"crypto/x509",
		"database/sql",
		"encoding", "encoding/asn1", "encoding/base32", "encoding/base64",
		"encoding/binary", "encoding/csv", "encoding/hex", "encoding/json",
		"encoding/pem", "encoding/xml",
		"errors", "flag", "fmt",
		"hash", "hash/adler32", "hash/crc32",
		"html", "html/template",
		"image", "image/color", "image/draw", "image/gif", "image/jpeg",
		"image/png",
		"io", "io/fs", "iter",
		"log", "log/slog",
		"maps", "math", "math/big", "math/rand",
		"mime", "mime/multipart", "mime/quotedprintable",
		"net", "net/http", "net/mail", "net/netip", "net/smtp", "net/textproto",
		"net/url",
		"os", "os/exec", "os/signal",
		"path", "path/filepath",
		"reflect", "regexp",
		"slices", "sort", "strconv", "strings",
		"sync", "sync/atomic", "syscall",
		"text/tabwriter", "text/template",
		"time",
		"unicode", "unicode/utf16", "unicode/utf8",
	}
}
