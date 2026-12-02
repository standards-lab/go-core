package event_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/standards-lab/go-core/event"
)

func TestJSONRoundTrip(t *testing.T) {
	indented := sample()
	indented.Data = []byte("{\n  \"id\": 42\n}")
	binary := sample()
	binary.DataContentType = "application/octet-stream"
	binary.Data = []byte{0, 1, 2, 0xff}
	text := sample()
	text.DataContentType = "text/plain; charset=utf-8"
	text.Data = []byte(`{"looks":"like json"}`)
	badJSON := sample()
	badJSON.Data = []byte(`{"id":`)
	padded := sample()
	padded.Data = []byte(" 42\n")
	suffix := sample()
	suffix.DataContentType = "application/cloudevents-grant+json"
	untypedJSON := event.Event{ID: "1", Source: "/s", Type: "t", Data: []byte(`[1, 2]`)}
	untypedBinary := event.Event{ID: "1", Source: "/s", Type: "t", Data: []byte("not json")}
	null := sample()
	null.Data = []byte("null")

	cases := map[string]event.Event{
		"full":                 sample(),
		"minimal":              {ID: "1", Source: "/s", Type: "t"},
		"extensions only":      {ID: "1", Source: "/s", Type: "t", Extensions: map[string]string{"a": "1", "b": "x"}},
		"indented json data":   indented,
		"binary data":          binary,
		"non-json type":        text,
		"invalid json data":    badJSON,
		"padded json data":     padded,
		"+json suffix":         suffix,
		"untyped json data":    untypedJSON,
		"untyped non-json":     untypedBinary,
		"json null data":       null,
		"escaped string attrs": {ID: `"<&>"`, Source: "/s\n", Type: "t\u2028"},
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			doc, err := event.EncodeJSON(want)
			if err != nil {
				t.Fatalf("EncodeJSON: %v", err)
			}
			got, err := event.DecodeJSON(doc)
			if err != nil {
				t.Fatalf("DecodeJSON(%s): %v", doc, err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("round trip through %s:\n got %+v\nwant %+v", doc, got, want)
			}
		})
	}
}

func TestEncodeJSONMembers(t *testing.T) {
	e := sample()
	e.Time = time.Date(2026, 7, 1, 14, 0, 0, 5, time.Local)
	doc, err := event.EncodeJSON(e)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(doc, &got); err != nil {
		t.Fatalf("not a JSON object: %v: %s", err, doc)
	}
	want := map[string]string{
		"specversion":     `"1.0"`,
		"id":              `"7f3c"`,
		"source":          `"/grants"`,
		"type":            `"lab.grant.approved"`,
		"subject":         `"grant/42"`,
		"datacontenttype": `"application/json"`,
		"dataschema":      `"https://example.com/schemas/grant.json"`,
		"time":            `"2026-07-01T13:00:00.000000005Z"`,
		"traceparent":     `"00-abc-def-01"`,
		"data":            `{"id":42}`,
	}
	if len(got) != len(want) {
		t.Errorf("members %s, want %v", doc, want)
	}
	for name, v := range want {
		if string(got[name]) != v {
			t.Errorf("%s = %s, want %s", name, got[name], v)
		}
	}
}

func TestEncodeJSONDataBase64(t *testing.T) {
	cases := map[string]event.Event{
		"non-json type":     {ID: "1", Source: "/s", Type: "t", DataContentType: "text/plain", Data: []byte("42")},
		"invalid json data": {ID: "1", Source: "/s", Type: "t", DataContentType: "application/json", Data: []byte("{")},
		"untyped non-json":  {ID: "1", Source: "/s", Type: "t", Data: []byte("hello")},
	}
	for name, e := range cases {
		t.Run(name, func(t *testing.T) {
			doc, err := event.EncodeJSON(e)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal(doc, &got); err != nil {
				t.Fatal(err)
			}
			if _, ok := got["data"]; ok {
				t.Errorf("data member written in %s", doc)
			}
			var b64 string
			if err := json.Unmarshal(got["data_base64"], &b64); err != nil || b64 == "" {
				t.Errorf("data_base64 missing in %s", doc)
			}
		})
	}
}

func TestEncodeJSONRefusesInvalid(t *testing.T) {
	cases := map[string]event.Event{
		"missing id":     {Source: "/s", Type: "t"},
		"bad extension":  {ID: "1", Source: "/s", Type: "t", Extensions: map[string]string{"Bad": "x"}},
		"shadowing name": {ID: "1", Source: "/s", Type: "t", Extensions: map[string]string{"data": "x"}},
	}
	for name, e := range cases {
		t.Run(name, func(t *testing.T) {
			if doc, err := event.EncodeJSON(e); err == nil {
				t.Errorf("EncodeJSON = %s, want an error", doc)
			}
		})
	}
}

func TestDecodeJSONSpecExamples(t *testing.T) {
	at := time.Date(2018, 4, 5, 17, 31, 0, 0, time.UTC)
	ext := map[string]string{"comexampleextension1": "value", "comexampleothervalue": "5"}
	cases := map[string]event.Event{
		"binary.json": {
			ID: "A234-1234-1234", Source: "/mycontext", Type: "com.example.someevent", Time: at,
			DataContentType: "application/vnd.apache.thrift.binary",
			Data:            []byte{0, 1, 2, 3, 4, 0xff}, Extensions: ext,
		},
		"xml.json": {
			ID: "B234-1234-1234", Source: "/mycontext", Type: "com.example.someevent", Time: at,
			DataContentType: "text/xml",
			Data:            []byte(`<much wow="xml"/>`), Extensions: ext,
		},
		"object.json": {
			ID: "C234-1234-1234", Source: "/mycontext", Type: "com.example.someevent", Time: at,
			DataContentType: "application/json",
			Data: []byte(`{
        "appinfoA" : "abc",
        "appinfoB" : 123,
        "appinfoC" : true
    }`), Extensions: ext,
		},
		"string.json": {
			ID: "D234-1234-1234", Source: "/mycontext", Type: "com.example.someevent",
			Data: []byte(`"I'm just a string"`),
		},
	}
	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			doc, err := os.ReadFile(filepath.Join("testdata", "json", name))
			if err != nil {
				t.Fatal(err)
			}
			got, err := event.DecodeJSON(doc)
			if err != nil {
				t.Fatalf("DecodeJSON: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("decoded:\n got %+v\nwant %+v", got, want)
			}
		})
	}
}

func TestDecodeJSONNullIsAbsent(t *testing.T) {
	doc := `{"specversion":"1.0","id":"1","source":"/s","type":"t",
		"subject":null,"time":null,"datacontenttype":null,"dataschema":null,
		"data_base64":null,"ext":null}`
	got, err := event.DecodeJSON([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	want := event.Event{ID: "1", Source: "/s", Type: "t"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("decoded:\n got %+v\nwant %+v", got, want)
	}
}

func TestDecodeJSONTimeInUTC(t *testing.T) {
	doc := `{"specversion":"1.0","id":"1","source":"/s","type":"t","time":"2026-07-01T15:00:00.5+02:00"}`
	got, err := event.DecodeJSON([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 7, 1, 13, 0, 0, 500000000, time.UTC)
	if got.Time.Location() != time.UTC || !got.Time.Equal(want) {
		t.Errorf("Time = %v, want %v in UTC", got.Time, want)
	}
}

func TestDecodeJSONExtensionTypes(t *testing.T) {
	doc := `{"specversion":"1.0","id":"1","source":"/s","type":"t",
		"flag":true,"off":false,"count":-12,"name":"x"}`
	got, err := event.DecodeJSON([]byte(doc))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"flag": "true", "off": "false", "count": "-12", "name": "x"}
	if !reflect.DeepEqual(got.Extensions, want) {
		t.Errorf("Extensions = %v, want %v", got.Extensions, want)
	}
}

func TestDecodeJSONRefuses(t *testing.T) {
	const head = `"id":"1","source":"/s","type":"t"`
	cases := map[string]string{
		"not json":                `{"specversion":`,
		"not an object":           `["1.0"]`,
		"missing specversion":     `{` + head + `}`,
		"wrong specversion":       `{"specversion":"0.3",` + head + `}`,
		"numeric specversion":     `{"specversion":1.0,` + head + `}`,
		"missing id":              `{"specversion":"1.0","source":"/s","type":"t"}`,
		"missing source":          `{"specversion":"1.0","id":"1","type":"t"}`,
		"missing type":            `{"specversion":"1.0","id":"1","source":"/s"}`,
		"null id":                 `{"specversion":"1.0","id":null,"source":"/s","type":"t"}`,
		"numeric id":              `{"specversion":"1.0","id":1,"source":"/s","type":"t"}`,
		"bad time":                `{"specversion":"1.0",` + head + `,"time":"yesterday"}`,
		"numeric time":            `{"specversion":"1.0",` + head + `,"time":1}`,
		"uppercase extension":     `{"specversion":"1.0",` + head + `,"Trace":"x"}`,
		"punctuated extension":    `{"specversion":"1.0",` + head + `,"trace-id":"x"}`,
		"object extension":        `{"specversion":"1.0",` + head + `,"ext":{"a":1}}`,
		"fractional extension":    `{"specversion":"1.0",` + head + `,"ext":1.5}`,
		"out of range extension":  `{"specversion":"1.0",` + head + `,"ext":4294967296}`,
		"data and data_base64":    `{"specversion":"1.0",` + head + `,"data":1,"data_base64":"AA=="}`,
		"invalid base64":          `{"specversion":"1.0",` + head + `,"data_base64":"!!"}`,
		"numeric data_base64":     `{"specversion":"1.0",` + head + `,"data_base64":1}`,
		"trailing document":       `{"specversion":"1.0",` + head + `} {}`,
		"numeric datacontenttype": `{"specversion":"1.0",` + head + `,"datacontenttype":1}`,
	}
	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			if e, err := event.DecodeJSON([]byte(doc)); err == nil {
				t.Errorf("DecodeJSON = %+v, want an error", e)
			} else if !strings.HasPrefix(err.Error(), "event: ") {
				t.Errorf("error %q lacks the package prefix", err)
			}
		})
	}
}
