package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/corani/adr/internal/adr"
	"github.com/corani/adr/internal/config"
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

	if err := Init(conf); err != nil {
		t.Fatalf("Init: %v", err)
	}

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
	if err != nil {
		t.Fatalf("ByID(%d): %v", number, err)
	}

	if record.Status != wantStatus {
		t.Errorf("ADR %d status = %q, want %q", number, record.Status, wantStatus)
	}

	if record.Link != wantLink {
		t.Errorf("ADR %d link = %d, want %d", number, record.Link, wantLink)
	}

	return record
}

func TestCreateSupersedes(t *testing.T) {
	t.Parallel()

	conf := setupTestADRRepo(t)
	ctx := context.Background()

	if err := Create(ctx, conf, "Use MySQL", CreateOptions{Supersedes: 0}); err != nil {
		t.Fatalf("Create first ADR: %v", err)
	}

	first, err := adr.ByID(conf, 1)
	if err != nil {
		t.Fatalf("ByID(1): %v", err)
	}

	first.Status = adr.StatusAccepted
	first.Custom = map[string]any{"owner": "platform"}

	if err := adr.Update(conf, first); err != nil {
		t.Fatalf("adr.Update(1): %v", err)
	}

	if err := Create(ctx, conf, "Use PostgreSQL", CreateOptions{Supersedes: 1}); err != nil {
		t.Fatalf("Create superseding ADR: %v", err)
	}

	const secondID = adr.Number(2)

	updatedFirst := assertADRState(t, conf, 1, adr.StatusSuperseded, secondID)
	if owner, ok := updatedFirst.Custom["owner"]; !ok || owner != "platform" {
		t.Errorf("ADR 1 custom frontmatter lost: %#v", updatedFirst.Custom)
	}

	assertADRState(t, conf, secondID, adr.StatusProposed, 1)

	indexBytes, err := os.ReadFile(filepath.Join(conf.Project, conf.Root, "README.md")) // #nosec G304
	if err != nil {
		t.Fatalf("ReadFile README.md: %v", err)
	}

	index := string(indexBytes)
	if !strings.Contains(index, "| superseded |") || !strings.Contains(index, "Use PostgreSQL") {
		t.Errorf("README.md not updated as expected:\n%s", index)
	}
}

func TestCreateSupersedesValidation(t *testing.T) {
	t.Parallel()

	t.Run("missing superseded ADR does not create new file", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		const missingID = 99

		err := Create(context.Background(), conf, "Orphan ADR", CreateOptions{Supersedes: missingID})
		if err == nil {
			t.Fatal("expected error for missing superseded ADR")
		}

		list, listErr := adr.List(conf)
		if listErr != nil {
			t.Fatalf("adr.List: %v", listErr)
		}

		if len(list) != 0 {
			t.Errorf("expected no ADRs created on failure, got %d", len(list))
		}
	})

	t.Run("negative superseded ADR rejected", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		err := Create(context.Background(), conf, "Bad ADR", CreateOptions{Supersedes: -1})
		if !errors.Is(err, ErrInvalidSuperseded) {
			t.Errorf("err = %v, want ErrInvalidSuperseded", err)
		}
	})
}

func TestUpdateSupersedes(t *testing.T) {
	t.Parallel()

	conf := setupTestADRRepo(t)
	ctx := context.Background()

	if err := Create(ctx, conf, "Use MySQL", CreateOptions{Supersedes: 0}); err != nil {
		t.Fatalf("Create ADR 1: %v", err)
	}

	if err := Create(ctx, conf, "Use PostgreSQL", CreateOptions{Supersedes: 0}); err != nil {
		t.Fatalf("Create ADR 2: %v", err)
	}

	const secondID = 2

	if err := Update(conf, secondID, string(adr.StatusAccepted), UpdateOptions{Supersedes: 1}); err != nil {
		t.Fatalf("Update ADR 2: %v", err)
	}

	assertADRState(t, conf, 1, adr.StatusSuperseded, secondID)
	assertADRState(t, conf, secondID, adr.StatusAccepted, 1)
}

func TestUpdateSupersedesValidation(t *testing.T) {
	t.Parallel()

	t.Run("cannot supersede itself", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		if err := Create(context.Background(), conf, "Use MySQL", CreateOptions{Supersedes: 0}); err != nil {
			t.Fatalf("Create ADR 1: %v", err)
		}

		err := Update(conf, 1, string(adr.StatusAccepted), UpdateOptions{Supersedes: 1})
		if !errors.Is(err, ErrSelfSupersede) {
			t.Errorf("err = %v, want ErrSelfSupersede", err)
		}
	})

	t.Run("missing superseded ADR leaves target unchanged", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		if err := Create(context.Background(), conf, "Use MySQL", CreateOptions{Supersedes: 0}); err != nil {
			t.Fatalf("Create ADR 1: %v", err)
		}

		const missingID = 99

		err := Update(conf, 1, string(adr.StatusAccepted), UpdateOptions{Supersedes: missingID})
		if err == nil {
			t.Fatal("expected error for missing superseded ADR")
		}

		first, getErr := adr.ByID(conf, 1)
		if getErr != nil {
			t.Fatalf("ByID(1): %v", getErr)
		}

		if first.Status != adr.StatusProposed {
			t.Errorf("ADR 1 status mutated to %q, want %q", first.Status, adr.StatusProposed)
		}
	})

	t.Run("negative superseded ADR rejected", func(t *testing.T) {
		t.Parallel()

		conf := setupTestADRRepo(t)

		err := Update(conf, 1, string(adr.StatusAccepted), UpdateOptions{Supersedes: -1})
		if !errors.Is(err, ErrInvalidSuperseded) {
			t.Errorf("err = %v, want ErrInvalidSuperseded", err)
		}
	})
}
