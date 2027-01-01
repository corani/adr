package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input   string
		want    Format
		wantErr bool
	}{
		{"md", FormatMd, false},
		{"raw", FormatRaw, false},
		{"json", FormatJSON, false},
		{"", FormatMd, true},
		{"html", FormatMd, true},
		{"MD", FormatMd, true},
	}

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			got, err := ParseFormat(test.input)

			if test.wantErr {
				assert.Error(t, err, "ParseFormat(%q)", test.input)

				return
			}

			require.NoError(t, err, "ParseFormat(%q)", test.input)
			assert.Equal(t, test.want, got, "ParseFormat(%q)", test.input)
		})
	}
}
