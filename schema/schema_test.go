package schema

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/Betterment/testtrack-cli/serializers"
	"github.com/stretchr/testify/require"
)

func TestSortSchemaVersionsByHash(t *testing.T) {
	schema := &serializers.Schema{SchemaVersions: []string{
		"2020011712345",
		"2020011712346",
		"2020011712347",
		"2020011712348",
		"2020011712349",
	}}
	sortSchemaVersions(schema)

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

func TestReadRejectsOlderSerializerVersion(t *testing.T) {
	withSchemaFile(t, `
serializer_version: 1
schema_version: "2020011712345"
`)

	_, err := Read()
	require.Error(t, err)
	require.Contains(t, err.Error(), "testtrack schema upgrade")
}

func TestUpgradeConvertsInPlacePreservingBodyWithoutReplaying(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	require.NoError(t, os.MkdirAll("testtrack/migrate", 0755))

	// A v1 schema whose body references a split that has NO create migration on
	// disk — i.e. it could not be rebuilt by replaying (the retail case).
	require.NoError(t, os.WriteFile(filepath.Join("testtrack", "schema.yml"), []byte(`
serializer_version: 1
schema_version: "2020011712346"
splits:
- name: legacy_split_created_out_of_band
  weights:
    "false": 100
    "true": 0
`), 0644))

	// Migration files on disk decide that orphan split — replaying these from
	// scratch would fail, but upgrade doesn't replay.
	writeSplitMigration(t, "2020011712345", "some_other_split")
	require.NoError(t, os.WriteFile(filepath.Join("testtrack", "migrate", "2020011712346_create_split_decision_legacy_split_created_out_of_band.yml"),
		[]byte("serializer_version: 1\nsplit_decision:\n  split: legacy_split_created_out_of_band\n  variant: \"false\"\n"), 0644))

	schema, err := Upgrade()
	require.NoError(t, err)

	require.Equal(t, serializers.SerializerVersion, schema.SerializerVersion)
	// Version list rebuilt from the migration filenames.
	require.ElementsMatch(t, []string{"2020011712345", "2020011712346"}, schema.SchemaVersions)
	// Materialized body preserved as-is (not replayed/rebuilt).
	require.Len(t, schema.Splits, 1)
	require.Equal(t, "legacy_split_created_out_of_band", schema.Splits[0].Name)

	// And the file is now readable by the normal guarded Read().
	reread, err := Read()
	require.NoError(t, err)
	require.Equal(t, serializers.SerializerVersion, reread.SerializerVersion)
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
