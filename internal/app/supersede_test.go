package app

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/corani/adr/internal/adr"
	"github.com/corani/adr/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestADRRepo(t *testing.T) *config.Config {
	t.Helper()

	dir := t.TempDir()
	adrDir := "docs/adr"
	conf := &config.Config{
		Root:          adrDir,
		AdrTemplate:   filepath.Join(adrDir, "adr-template.md"),
		IndexTemplate: filepath.Join(adrDir, "index-template.md"),
		Project:       dir,
	}

	require.NoError(t, Init(conf))

	return conf
}

func assertADRState(
	t *testing.T,
	conf *config.Config,
	number adr.Number,
	wantStatus adr.Status,
	wantLink adr.Number,
) *adr.Adr {
	t.Helper()

	record, err := adr.ByID(conf, number)
	require.NoError(t, err, "ByID(%d)", number)

	assert.Equal(t, wantStatus, record.Status, "ADR %d status", number)
	assert.Equal(t, wantLink, record.Link, "ADR %d link", number)

	return record
}

func TestCreateSupersedes(t *testing.T) {
	t.Parallel()

	conf := setupTestADRRepo(t)
	ctx := context.Background()

	require.NoError(t, Create(ctx, conf, "Use MySQL", CreateOptions{Supersedes: 0}))

	first, err := adr.ByID(conf, 1)
	require.NoError(t, err)

	first.Status = adr.StatusAccepted
	first.Custom = map[string]any{"owner": "platform"}

	require.NoError(t, adr.Update(conf, first))
	require.NoError(t, Create(ctx, conf, "Use PostgreSQL", CreateOptions{Supersedes: 1}))

	const secondID = adr.Number(2)

	updatedFirst := assertADRState(t, conf, 1, adr.StatusSuperseded, secondID)
	assert.Equal(t, "platform", updatedFirst.Custom["owner"], "ADR 1 custom frontmatter: %#v", updatedFirst.Custom)

	assertADRState(t, conf, secondID, adr.StatusProposed, 1)

	indexBytes, err := os.ReadFile(filepath.Join(conf.Project, conf.Root, "README.md")) // #nosec G304
	require.NoError(t, err)

	index := string(indexBytes)
	assert.Contains(t, index, "| superseded |")
	assert.Contains(t, index, "Use PostgreSQL")
}

func TestCreateSupersedesValidation(t *testing.T) {
	t.Parallel()

	t.Run("missing superseded ADR does not create new file", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		const missingID = 99

		err := Create(context.Background(), conf, "Orphan ADR", CreateOptions{Supersedes: missingID})
		require.Error(t, err, "expected error for missing superseded ADR")

		list, listErr := adr.List(conf)
		require.NoError(t, listErr)

		assert.Empty(t, list, "expected no ADRs created on failure")
	})

	t.Run("negative superseded ADR rejected", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		err := Create(context.Background(), conf, "Bad ADR", CreateOptions{Supersedes: -1})
		assert.ErrorIs(t, err, ErrInvalidSuperseded)
	})
}

func TestUpdateSupersedes(t *testing.T) {
	t.Parallel()

	conf := setupTestADRRepo(t)
	ctx := context.Background()

	require.NoError(t, Create(ctx, conf, "Use MySQL", CreateOptions{Supersedes: 0}))
	require.NoError(t, Create(ctx, conf, "Use PostgreSQL", CreateOptions{Supersedes: 0}))

	const secondID = 2

	require.NoError(t, Update(conf, secondID, string(adr.StatusAccepted), UpdateOptions{Supersedes: 1}))

	assertADRState(t, conf, 1, adr.StatusSuperseded, secondID)
	assertADRState(t, conf, secondID, adr.StatusAccepted, 1)
}

func TestUpdateSupersedesValidation(t *testing.T) {
	t.Parallel()

	t.Run("cannot supersede itself", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		require.NoError(t, Create(context.Background(), conf, "Use MySQL", CreateOptions{Supersedes: 0}))

		err := Update(conf, 1, string(adr.StatusAccepted), UpdateOptions{Supersedes: 1})
		assert.ErrorIs(t, err, ErrSelfSupersede)
	})

	t.Run("missing superseded ADR leaves target unchanged", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		require.NoError(t, Create(context.Background(), conf, "Use MySQL", CreateOptions{Supersedes: 0}))

		const missingID = 99

		err := Update(conf, 1, string(adr.StatusAccepted), UpdateOptions{Supersedes: missingID})
		require.Error(t, err, "expected error for missing superseded ADR")

		first, getErr := adr.ByID(conf, 1)
		require.NoError(t, getErr)

		assert.Equal(t, adr.StatusProposed, first.Status)
	})

	t.Run("negative superseded ADR rejected", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		err := Update(conf, 1, string(adr.StatusAccepted), UpdateOptions{Supersedes: -1})
		assert.ErrorIs(t, err, ErrInvalidSuperseded)
	})
}
