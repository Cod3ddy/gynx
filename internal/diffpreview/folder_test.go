package diffpreview

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuild_DestinationFolder(t *testing.T) {
	testCases := []struct {
		name           string
		command        string
		args           []string
		wantApplicable bool
	}{
		{name: "copy over a file in the folder", command: "cp", args: []string{"notes.txt", "folder"}, wantApplicable: true},
		{name: "trailing slash", command: "cp", args: []string{"notes.txt", "folder/"}, wantApplicable: true},
		{name: "move over a file in the folder", command: "mv", args: []string{"notes.txt", "folder/"}, wantApplicable: true},
		{name: "source in another folder", command: "cp", args: []string{"other/notes.txt", "folder/"}, wantApplicable: true},
		{name: "folder without that file", command: "cp", args: []string{"new.txt", "folder/"}},
		{name: "folder with a subfolder of that name", command: "cp", args: []string{"sub", "folder/"}},
		{name: "source is a folder", command: "cp", args: []string{"-r", "other", "folder/"}},
		{name: "keeps parent folders", command: "cp", args: []string{"--parents", "other/notes.txt", "folder/"}},
		{name: "target folder option before two files", command: "cp", args: []string{"--target-directory=folder", "notes.txt", "new.txt"}},
		{name: "short target folder option before two files", command: "cp", args: []string{"-tfolder", "notes.txt", "new.txt"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			require.NoError(t, os.MkdirAll(filepath.Join("folder", "sub"), 0o755))
			require.NoError(t, os.Mkdir("other", 0o755))
			for path, content := range map[string]string{
				"notes.txt":        "new\n",
				"new.txt":          "brand new\n",
				"sub":              "plain file\n",
				"other/notes.txt":  "new\n",
				"folder/notes.txt": "old\n",
			} {
				require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
			}

			result := Build(tc.command, tc.args)

			assert.Equal(t, tc.wantApplicable, result.Applicable)
			if tc.wantApplicable {
				assert.Contains(t, result.Text, "--- folder/notes.txt")
				assert.Contains(t, result.Text, "-old")
				assert.Contains(t, result.Text, "+new")
			}
		})
	}
}

func TestBuild_LineBreakInFileNameStaysOnOneLine(t *testing.T) {
	dir := t.TempDir()
	src := writeFile(t, dir, "src\n+fake line", []byte("new\n"))
	dest := writeFile(t, dir, "dest.txt", []byte("old\n"))

	result := Build("cp", []string{src, dest})

	require.True(t, result.Applicable)
	assert.NotContains(t, result.Text, "\n+fake line")
	assert.Contains(t, result.Text, `src\n+fake line`)
}
