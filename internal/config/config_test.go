package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	defaults := Default()

	// Expected configuration for a partially populated file.
	partial := defaults
	partial.Port = 5000

	tests := []struct {
		name       string
		content    string
		createFile bool
		want       Config
		wantErr    bool
	}{
		{
			name: "missing file",
			want: defaults,
		},
		{
			name:       "valid file",
			createFile: true,
			content: `{
				"data_dir": "/tmp/geektalk",
				"port": 5001,
				"bootstrap": ["/ip4/127.0.0.1/tcp/4001"],
				"log_level": "debug"
			}`,
			want: Config{
				DataDir:   "/tmp/geektalk",
				Port:      5001,
				Bootstrap: []string{"/ip4/127.0.0.1/tcp/4001"},
				LogLevel:  "debug",
			},
		},
		{
			name:       "partial file",
			createFile: true,
			content:    `{"port": 5000}`,
			want:       partial,
		},
		{
			name:       "invalid JSON",
			createFile: true,
			content:    `{"port": `,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a temporary directory for this test.
			dir := t.TempDir()
			path := filepath.Join(dir, "config.json")

			// Create the config file when required.
			if tt.createFile {
				err := os.WriteFile(path, []byte(tt.content), 0600)
				if err != nil {
					t.Fatalf("failed to create config file: %v", err)
				}
			}

			// Load configuration.
			got, err := Load(path)

			// Check expected errors.
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}

				if !strings.Contains(err.Error(), path) {
					t.Errorf("error %q does not contain file path %q", err, path)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			// Compare actual and expected configurations.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
