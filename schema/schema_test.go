package schema

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/Betterment/testtrack-cli/serializers"
	"github.com/stretchr/testify/require"
)

func TestSortAlphabeticallyOrdersVersionsByHash(t *testing.T) {
	// Fed in timestamp-ascending order. The expected order below is the hard-coded
	// sha1-of-version ordering (see the sha1 hex in the trailing comments) -- it's
	// deliberately not derived from hashVersion so the test fails if the ordering
	// function changes, no-ops, or regresses to a plain lexical/timestamp sort.
	schema := &serializers.Schema{SchemaVersions: []string{
		"2020011712345",
		"2020011712346",
		"2020011712347",
		"2020011712348",
		"2020011712349",
	}}
	SortAlphabetically(schema)

	expected := []string{
		"2020011712349", // 0dfad45993f8e2122515814d8e62f676fcb33841
		"2020011712347", // 13af4b988d91f57f71abeb0d657c24a18fba27d7
		"2020011712346", // 529bb729c31584a72d98669cf1daa0b9509379ce
		"2020011712348", // a467c4bdcdbdac7030e77951932029e03a8d0920
		"2020011712345", // bef98a4d8faa7aea1b347fb834a25c01be3c44d2
	}
	require.Equal(t, expected, schema.SchemaVersions, "versions should be ordered by sha1 of the version")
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
