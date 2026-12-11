package maxibot

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewBot(t *testing.T) {
	tests := []struct {
		name      string
		token     string
		wantToken string
		wantErr   bool
	}{
		{
			name:      "valid",
			token:     "test-token",
			wantToken: "test-token",
			wantErr:   false,
		},
		{
			name:      "empty",
			token:     "",
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "whitespace",
			token:     "      ",
			wantToken: "",
			wantErr:   true,
		},
		{
			name:      "trimmed",
			token:     "   test-token           ",
			wantToken: "test-token",
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := NewBot(Settings{Token: tt.token})

			if tt.wantErr {
				require.Error(t, err)
				require.Nil(t, b)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, b)
			require.Equal(t, tt.wantToken, b.token)
		})
	}
}
