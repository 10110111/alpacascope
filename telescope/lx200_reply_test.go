package telescope

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/synfinatic/alpacascope/alpaca"
)

func TestLX200RightAscensionReply(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/telescope/0/rightascension" {
			t.Errorf("unexpected Alpaca request: %s", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"Value":5.258333333333334}`)
	}))
	defer server.Close()
	addr := server.Listener.Addr().(*net.TCPAddr)
	scope := alpaca.NewTelescope(0, alpaca.NotTracking, alpaca.NewAlpaca(1, addr.IP.String(), int32(addr.Port)))

	tests := []struct {
		name          string
		highPrecision bool
		reply         string
	}{
		{"low precision", false, "05:15.5#"},
		{"high precision", true, "05:15:30#"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := &LX200{HighPrecision: test.highPrecision}
			request := []byte(":GR#")
			reply, consumed := state.lx200_command(scope, len(request), request)
			require.Equal(t, len(request), consumed)
			require.Equal(t, test.reply, string(reply))
		})
	}
}
