package telescope

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/synfinatic/alpacascope/alpaca"
)

func TestLX200SetTargetDeclination(t *testing.T) {
	tests := []struct {
		name        string
		command     string
		declination float64
		reply       string
	}{
		{"Stellarium long format", ":Sd-21\xdf14:01#", -21.23361111111111, "1"},
		{"asterisk long format", ":Sd+21*14:01#", 21.23361111111111, "1"},
		{"asterisk short format", ":Sd-00*30#", -0.5, "1"},
		{"degree byte short format", ":Sd+21\xdf30#", 21.5, "1"},
		{"at the pole", ":Sd-90*00:00#", -90, "1"},
		{"past the pole", ":Sd+90*00:01#", 0, "0"},
		{"invalid sign", ":SdE21*14:01#", 0, "0"},
		{"invalid separator", ":Sd-21!14:01#", 0, "0"},
		{"invalid minutes", ":Sd+21*60#", 0, "0"},
		{"invalid seconds", ":Sd+21*14:60#", 0, "0"},
	}
	requests := make(chan string, len(tests))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/api/v1/telescope/0/targetdeclination" {
			t.Errorf("unexpected Alpaca request: %s %s", r.Method, r.URL.Path)
		}
		requests <- r.FormValue("TargetDeclination")
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"ErrorNumber":0}`)
	}))
	defer server.Close()
	addr := server.Listener.Addr().(*net.TCPAddr)
	scope := alpaca.NewTelescope(0, alpaca.NotTracking, alpaca.NewAlpaca(1, addr.IP.String(), int32(addr.Port)))

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := &LX200{}
			reply, consumed := state.lx200_command(scope, len(test.command), []byte(test.command))
			require.Equal(t, len(test.command), consumed)
			require.Equal(t, test.reply, string(reply))
			if test.reply == "0" {
				require.Empty(t, requests)
				return
			}
			require.Len(t, requests, 1)
			declination, err := strconv.ParseFloat(<-requests, 64)
			require.NoError(t, err)
			require.InDelta(t, test.declination, declination, 1e-9)
		})
	}
}
