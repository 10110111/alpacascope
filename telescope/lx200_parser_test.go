package telescope

import (
	"io"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLX200SkipsStellariumPrefix(t *testing.T) {
	state := &LX200{}
	request := []byte("#:GR#")
	reply, consumed := state.lx200_command(nil, len(request), request)
	require.Empty(t, reply)
	require.Equal(t, 1, consumed)
}

func TestLX200ConnectionFraming(t *testing.T) {
	tests := []struct {
		name   string
		writes []string
		reply  string
	}{
		{"leading delimiter", []string{"#:MA#"}, "1"},
		{"split command", []string{"#:", "M", "A", "#"}, "1"},
		{"batched commands after a short frame", []string{":#:MA#:MA#"}, "11"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := &LX200{}
			client, conn := net.Pipe()
			defer client.Close()
			require.NoError(t, client.SetDeadline(time.Now().Add(5*time.Second)))
			go state.HandleConnection(conn, nil)

			for _, command := range test.writes {
				_, err := io.WriteString(client, command)
				require.NoError(t, err)
			}

			reply := make([]byte, len(test.reply))
			_, err := io.ReadFull(client, reply)
			require.NoError(t, err)
			require.Equal(t, test.reply, string(reply))
		})
	}
}
