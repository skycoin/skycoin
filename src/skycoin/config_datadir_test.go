package skycoin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	"github.com/skycoin/skycoin/src/util/file"
)

func dataDirectoryTestToml(t *testing.T, extra string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fiber.toml")
	body := "[node]\ncoin_name = \"testcoin\"\n" + extra + "[params]\n"
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
	return path
}

func dataDirectoryAfterFlags(t *testing.T, tomlPath string, args []string) string {
	t.Helper()
	var c NodeConfig
	require.NoError(t, c.LoadFromFiberConfig(tomlPath))
	cmd := &cobra.Command{Use: "daemon", RunE: func(*cobra.Command, []string) error { return nil }}
	c.RegisterFlags(cmd)
	require.NoError(t, cmd.ParseFlags(args))
	return c.DataDirectory
}

func TestDataDirectoryPrecedence(t *testing.T) {
	withKey := dataDirectoryTestToml(t, "data_directory = \"/srv/testcoin-data\"\n")
	withoutKey := dataDirectoryTestToml(t, "")

	require.Equal(t, "/srv/testcoin-data", dataDirectoryAfterFlags(t, withKey, nil))
	require.Equal(t, "/tmp/flag-dir", dataDirectoryAfterFlags(t, withKey, []string{"--data-dir=/tmp/flag-dir"}))
	require.Equal(t, filepath.Join(file.UserHome(), ".testcoin"), dataDirectoryAfterFlags(t, withoutKey, nil))
}

func TestDataDirectoryExpandsHome(t *testing.T) {
	path := dataDirectoryTestToml(t, "data_directory = \"$HOME/.testcoin-alt\"\n")
	require.Equal(t, filepath.Join(file.UserHome(), ".testcoin-alt"), dataDirectoryAfterFlags(t, path, nil))
}
