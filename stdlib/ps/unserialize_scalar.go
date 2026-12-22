package ps

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/titpetric/phpscript/model"
)

func (p *unserializeParser) consumeByte(b byte) bool {
	if p.pos >= len(p.data) || p.data[p.pos] != b {
		return false
	}
	p.pos++
	return true
}

func (p *unserializeParser) consumeString(s string) bool {
	if !strings.HasPrefix(p.data[p.pos:], s) {
		return false
	}
	p.pos += len(s)
	return true
}

func (p *unserializeParser) readUntil(delim byte) (string, bool) {
	start := p.pos
	index := strings.IndexByte(p.data[start:], delim)
	if index < 0 {
		return "", false
	}
	p.pos = start + index + 1
	return p.data[start : start+index], true
}

func (p *unserializeParser) parseBool() (bool, bool) {
	if p.pos+4 > len(p.data) || p.data[p.pos] != 'b' || p.data[p.pos+1] != ':' || p.data[p.pos+3] != ';' {
		return false, false
	}
	switch p.data[p.pos+2] {
	case '0':
		p.pos += 4
		return false, true
	case '1':
		p.pos += 4
		return true, true
	}
	return false, false
}

func (p *unserializeParser) parseInt() (int64, bool) {
	if !p.consumeString("i:") {
		return 0, false
	}
	text, ok := p.readUntil(';')
	if !ok {
		return 0, false
	}
	return parseUnserializeInt(text)
}

func parseUnserializeInt(text string) (int64, bool) {
	if text == "" {
		return 0, false
	}
	sign := byte(0)
	digits := text
	if digits[0] == '+' || digits[0] == '-' {
		sign = digits[0]
		digits = digits[1:]
	}
	if digits == "" {
		return 0, false
	}
	for i := 0; i < len(digits); i++ {
		if digits[i] < '0' || digits[i] > '9' {
			return 0, false
		}
	}
	value, err := strconv.ParseInt(text, 10, 64)
	if err == nil {
		return value, true
	}
	if !errors.Is(err, strconv.ErrRange) {
		return 0, false
	}
	if sign == '-' {
		return math.MinInt64, true
	}
	return math.MaxInt64, true
}

func parseUnserializeCount(text string) (int, bool) {
	if text == "" {
		return 0, false
	}
	for i := 0; i < len(text); i++ {
		if text[i] < '0' || text[i] > '9' {
			return 0, false
		}
	}
	value, err := strconv.Atoi(text)
	if err != nil || value < 0 {
		return 0, false
	}
	return value, true
}

func (p *unserializeParser) parseFloat() (float64, bool) {
	if !p.consumeString("d:") {
		return 0, false
	}
	text, ok := p.readUntil(';')
	if !ok {
		return 0, false
	}
	return parseUnserializeFloat(text)
}

func parseUnserializeFloat(text string) (float64, bool) {
	switch text {
	case "INF":
		return math.Inf(1), true
	case "-INF":
		return math.Inf(-1), true
	case "NAN":
		return math.NaN(), true
	}
	if !validUnserializeFloat(text) {
		return 0, false
	}
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func validUnserializeFloat(text string) bool {
	i := 0
	if i < len(text) && (text[i] == '+' || text[i] == '-') {
		i++
	}
	digits := 0
	for i < len(text) && text[i] >= '0' && text[i] <= '9' {
		i++
		digits++
	}
	if i < len(text) && text[i] == '.' {
		i++
		for i < len(text) && text[i] >= '0' && text[i] <= '9' {
			i++
			digits++
		}
	}
	if digits == 0 {
		return false
	}
	if i < len(text) && (text[i] == 'e' || text[i] == 'E') {
		i++
		if i < len(text) && (text[i] == '+' || text[i] == '-') {
			i++
		}
		exponent := 0
		for i < len(text) && text[i] >= '0' && text[i] <= '9' {
			i++
			exponent++
		}
		if exponent == 0 {
			return false
		}
	}
	return i == len(text)
}

func (p *unserializeParser) parseString() (string, bool) {
	if !p.consumeString("s:") {
		return "", false
	}
	return p.parseSizedString(`";`)
}

func (p *unserializeParser) parseSizedString(tail string) (string, bool) {
	text, ok := p.readUntil(':')
	if !ok {
		return "", false
	}
	length, ok := parseUnserializeCount(text)
	if !ok || !p.consumeByte('"') {
		return "", false
	}
	if length > len(p.data)-p.pos {
		return "", false
	}
	value := p.data[p.pos : p.pos+length]
	p.pos += length
	if !p.consumeString(tail) {
		return "", false
	}
	return value, true
}

func (p *unserializeParser) parseKey() (any, bool) {
	if p.pos >= len(p.data) {
		return nil, false
	}
	switch p.data[p.pos] {
	case 'i':
		value, ok := p.parseInt()
		return value, ok
	case 's':
		value, ok := p.parseString()
		if !ok {
			return nil, false
		}
		if number, err := strconv.ParseInt(value, 10, 64); err == nil && strconv.FormatInt(number, 10) == value {
			return number, true
		}
		return value, true
	}
	return nil, false
}

func (p *unserializeParser) parseReference() (any, bool) {
	kind := p.data[p.pos]
	if p.pos+1 >= len(p.data) || p.data[p.pos+1] != ':' {
		return nil, false
	}
	p.pos += 2
	text, ok := p.readUntil(';')
	if !ok {
		return nil, false
	}
	index, ok := parseUnserializeCount(text)
	if !ok || index < 1 || index > len(p.refs) {
		return nil, false
	}
	target := p.refs[index-1]
	if kind == 'r' {
		if _, ok := target.(*model.Object); !ok {
			return nil, false
		}
	}
	return target, true
}
