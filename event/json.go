package event

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// EncodeJSON maps a valid e to the CloudEvents JSON format: one JSON object
// whose top-level members are the context attributes and the extensions.
// The time attribute is written in UTC, as RFC 3339 with nanoseconds, and
// each extension as a JSON string. Data that is a JSON value under a JSON
// datacontenttype, one whose subtype is json or ends in +json, or under an
// absent one, is written verbatim as the data member; any other data is
// written base64-encoded as data_base64, so decoding returns the same bytes.
func EncodeJSON(e Event) ([]byte, error) {
	if err := e.Validate(); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteByte('{')
	member(&b, "specversion", SpecVersion)
	member(&b, "id", e.ID)
	member(&b, "source", e.Source)
	member(&b, "type", e.Type)
	if e.Subject != "" {
		member(&b, "subject", e.Subject)
	}
	if e.DataContentType != "" {
		member(&b, "datacontenttype", e.DataContentType)
	}
	if e.DataSchema != "" {
		member(&b, "dataschema", e.DataSchema)
	}
	if !e.Time.IsZero() {
		member(&b, "time", e.Time.UTC().Format(time.RFC3339Nano))
	}
	for _, name := range slices.Sorted(maps.Keys(e.Extensions)) {
		member(&b, name, e.Extensions[name])
	}
	if len(e.Data) > 0 {
		if jsonType(e.DataContentType) && verbatim(e.Data) {
			b.WriteString(`,"data":`)
			b.Write(e.Data)
		} else {
			member(&b, "data_base64", base64.StdEncoding.EncodeToString(e.Data))
		}
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// DecodeJSON reads an event from the CloudEvents JSON format. A member whose
// value is null is an absent attribute. Every context attribute must be a
// JSON string; an extension may also be a JSON boolean or an integer, and
// is returned as its JSON text. Any member that is not a context attribute,
// data, or data_base64 is an extension. The time attribute is parsed as RFC
// 3339 and returned in UTC, whatever offset it was written with. data_base64
// is decoded to its bytes. The data member under a JSON or absent
// datacontenttype is returned as its JSON text, verbatim; under any other,
// a JSON string is returned as the string's bytes and any other value as
// its JSON text. A document carrying both data and data_base64 is refused.
// The result must carry specversion 1.0 and pass [Event.Validate].
func DecodeJSON(doc []byte) (Event, error) {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(doc, &members); err != nil {
		return Event{}, fmt.Errorf("event: json: %w", err)
	}
	var e Event
	var version string
	var data, data64 json.RawMessage
	for name, raw := range members {
		if isNull(raw) && name != "data" {
			continue
		}
		var err error
		switch name {
		case "specversion":
			version, err = stringValue(raw)
		case "id":
			e.ID, err = stringValue(raw)
		case "source":
			e.Source, err = stringValue(raw)
		case "type":
			e.Type, err = stringValue(raw)
		case "subject":
			e.Subject, err = stringValue(raw)
		case "datacontenttype":
			e.DataContentType, err = stringValue(raw)
		case "dataschema":
			e.DataSchema, err = stringValue(raw)
		case "time":
			e.Time, err = timeValue(raw)
		case "data":
			data = raw
		case "data_base64":
			data64 = raw
		default:
			var v string
			v, err = extensionValue(raw)
			if err == nil {
				if e.Extensions == nil {
					e.Extensions = map[string]string{}
				}
				e.Extensions[name] = v
			}
		}
		if err != nil {
			return Event{}, fmt.Errorf("event: %s: %w", name, err)
		}
	}
	if version != SpecVersion {
		return Event{}, fmt.Errorf("event: specversion %q, want %q", version, SpecVersion)
	}
	body, err := dataValue(data, data64, e.DataContentType)
	if err != nil {
		return Event{}, err
	}
	if len(body) > 0 {
		e.Data = body
	}
	if err := e.Validate(); err != nil {
		return Event{}, err
	}
	return e, nil
}

func member(b *bytes.Buffer, name, value string) {
	if b.Len() > 1 {
		b.WriteByte(',')
	}
	k, _ := json.Marshal(name)
	v, _ := json.Marshal(value)
	b.Write(k)
	b.WriteByte(':')
	b.Write(v)
}

func jsonType(contentType string) bool {
	if contentType == "" {
		return true
	}
	mediaType, _, _ := strings.Cut(contentType, ";")
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	_, subtype, ok := strings.Cut(mediaType, "/")
	return ok && (subtype == "json" || strings.HasSuffix(subtype, "+json"))
}

func verbatim(data []byte) bool {
	return json.Valid(data) && len(bytes.TrimSpace(data)) == len(data)
}

func isNull(raw json.RawMessage) bool {
	return string(raw) == "null"
}

func stringValue(raw json.RawMessage) (string, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", errors.New("must be a JSON string")
	}
	return s, nil
}

func timeValue(raw json.RawMessage) (time.Time, error) {
	s, err := stringValue(raw)
	if err != nil {
		return time.Time{}, err
	}
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}

func extensionValue(raw json.RawMessage) (string, error) {
	switch {
	case raw[0] == '"':
		return stringValue(raw)
	case string(raw) == "true", string(raw) == "false":
		return string(raw), nil
	}
	if _, err := strconv.ParseInt(string(raw), 10, 32); err == nil {
		return string(raw), nil
	}
	return "", errors.New("must be a JSON string, boolean, or integer")
}

func dataValue(data, data64 json.RawMessage, contentType string) ([]byte, error) {
	switch {
	case data != nil && data64 != nil:
		return nil, errors.New("event: data and data_base64 are both present")
	case data64 != nil:
		s, err := stringValue(data64)
		if err != nil {
			return nil, fmt.Errorf("event: data_base64: %w", err)
		}
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			return nil, fmt.Errorf("event: data_base64: %w", err)
		}
		return b, nil
	case data != nil && !jsonType(contentType) && data[0] == '"':
		s, err := stringValue(data)
		if err != nil {
			return nil, fmt.Errorf("event: data: %w", err)
		}
		return []byte(s), nil
	}
	return data, nil
}
