package main

import "C"
import (
	"encoding/json"
	"runtime/cgo"
	"testing"

	"github.com/gwos/tcg/sdk/transit"
	"github.com/stretchr/testify/assert"
)

func testGoString(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"ASCII", "disk OK", "disk OK"},
		{"UTF-8", "café 中", "café 中"},
		{"Latin-1", "caf\xe9 \xb0C", "café °C"},
		{"Windows-1252", "It\x92s \x80 5 \x96 6", "It\u2019s \u20ac 5 \u2013 6"},
		{"undefined in Windows-1252", "a\x81b", "a\u0081b"},
		{"mixed", "café \xe9", "café é"},
		{"truncated UTF-8", "caf\xc3", "cafÃ"},
	}
	for _, it := range tests {
		t.Run(it.name, func(t *testing.T) {
			svc := new(transit.MonitoredService)
			h := cgo.NewHandle(svc)
			SetLastPluginOutput(C.ulong(h), cstr(t, it.value))
			SetPropertyStr(C.ulong(h), cstr(t, "Notes"), cstr(t, it.value))
			h.Delete()
			assert.Equal(t, it.want, svc.LastPluginOutput)
			assert.Equal(t, it.want, *svc.Properties["Notes"].StringValue)

			b, err := json.Marshal(svc)
			assert.NoError(t, err)
			assert.NotContains(t, string(b), "�")
		})
	}
}
