package schema

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"testing"

	"github.com/Betterment/testtrack-cli/serializers"
	"github.com/stretchr/testify/require"
)

func TestSortAlphabeticallyOrdersVersionsByHash(t *testing.T) {
	// Timestamp-ascending order; the hash ordering should differ from this so
	// that newly appended (newest-timestamp) versions scatter rather than
	// always landing at the end of the list.
	versions := []string{
		"2020011712345",
		"2020011712346",
		"2020011712347",
		"2020011712348",
		"2020011712349",
	}

	schema := &serializers.Schema{SchemaVersions: append([]string(nil), versions...)}
	SortAlphabetically(schema)

	expected := append([]string(nil), versions...)
	sort.Slice(expected, func(i, j int) bool {
		return hashVersion(expected[i]) < hashVersion(expected[j])
	})
	require.Equal(t, expected, schema.SchemaVersions, "versions should be ordered by hash")

	require.NotEqual(t, versions, schema.SchemaVersions,
		"hash ordering should scatter versions rather than preserve timestamp order")

	// Ordering must be stable across calls so the file doesn't churn.
	again := &serializers.Schema{SchemaVersions: append([]string(nil), versions...)}
	SortAlphabetically(again)
	require.Equal(t, schema.SchemaVersions, again.SchemaVersions, "hash ordering should be deterministic")
}

func TestReadRejectsNewerSerializerVersion(t *testing.T) {
	withSchemaFile(t, `
serializer_version: 99
schema_versions:
- "2020011712345"
`)

	_, err := Read()
	require.Error(t, err)
	require.Contains(t, err.Error(), "upgrade your testtrack CLI")
}

func TestReadAcceptsCurrentSerializerVersion(t *testing.T) {
	withSchemaFile(t, `
serializer_version: 2
schema_versions:
- "2020011712345"
- "2020011712346"
`)

	schema, err := Read()
	require.NoError(t, err)
	require.Equal(t, []string{"2020011712345", "2020011712346"}, schema.SchemaVersions)
}

func TestGenerateRecordsAllMigrationVersions(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.MkdirAll("testtrack/migrate", 0755))

	versions := []string{"2020011712345", "2020011712346", "2020011712347"}
	for i, version := range versions {
		writeSplitMigration(t, version, []string{"alpha_experiment", "bravo_experiment", "charlie_experiment"}[i])
	}

	schema, err := Generate()
	require.NoError(t, err)

	require.ElementsMatch(t, versions, schema.SchemaVersions,
		"every migration version should be recorded in schema_versions")
}

// withSchemaFile writes a schema file into a temp testtrack dir and chdirs there.
func withSchemaFile(t *testing.T, contents string) {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.MkdirAll("testtrack", 0755))
	require.NoError(t, os.WriteFile(filepath.Join("testtrack", "schema.yml"), []byte(contents), 0644))
}

func writeSplitMigration(t *testing.T, version, name string) {
	t.Helper()
	contents := "serializer_version: " + strconv.Itoa(serializers.SerializerVersion) + "\n" +
		"split:\n" +
		"  name: " + name + "\n" +
		"  weights:\n" +
		"    control: 50\n" +
		"    treatment: 50\n"
	path := filepath.Join("testtrack", "migrate", version+"_"+name+".yml")
	require.NoError(t, os.WriteFile(path, []byte(contents), 0644))
}
