package pgservice

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/testutil/pgcontract"
	"github.com/JochiRaider/cartulary/internal/testutil/postgrescatalog"
)

// TemplatePreparationTimeout is the existing physical-owner provisioning bound,
// shared by broker and native template preparation. Caller deadlines still clamp it.
const TemplatePreparationTimeout = 2 * time.Minute

// templateCatalogAdmissionTimeout bounds the wait for a template's catalog
// admission. The statements that follow run under the caller's deadline.
const templateCatalogAdmissionTimeout = 15 * time.Second

// newGenerationIdentity mints a physical generation identity: a positive
// 63-bit decimal, so it keeps the published generation format.
func newGenerationIdentity() (string, error) {
	var value [8]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", fmt.Errorf("mint postgres generation identity: %w", err)
	}
	identity := binary.BigEndian.Uint64(value[:]) >> 1
	if identity == 0 {
		identity = 1
	}
	return strconv.FormatUint(identity, 10), nil
}

// initializeCluster runs cluster prerequisites in a seed builder's unpublished
// cluster and returns the identity the server reports.
func initializeCluster(ctx context.Context, adminDSN string) (string, error) {
	db, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return "", err
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()
	if err = pgcontract.InitializeCluster(ctx, tx); err != nil {
		return "", err
	}
	generation, err := pgcontract.ClusterIdentity(ctx, tx)
	if err != nil {
		return "", err
	}
	if err = tx.Commit(); err != nil {
		return "", err
	}
	return generation, nil
}

// serverGeneration returns the identity the running server reports. Seeded
// generations share data-directory identity, so the server setting is the
// only proof of which generation answered.
func serverGeneration(ctx context.Context, adminDSN string) (string, error) {
	db, err := sql.Open("pgx", adminDSN)
	if err != nil {
		return "", err
	}
	defer db.Close()
	return pgcontract.ClusterIdentity(ctx, db)
}

// probeCluster is one readiness probe. It opens a handle of its own on the
// admin endpoint, reports the first SQL connection and then verifies the
// server as production admission requires. A trace, when the acquisition
// installed one, observes the handle's lookups and dials.
func probeCluster(ctx context.Context, dsn string, trace *endpointTrace, connected func(context.Context)) error {
	var db *sql.DB
	var err error
	if trace != nil {
		config, parseErr := pgx.ParseConfig(dsn)
		if parseErr != nil {
			return parseErr
		}
		trace.observeConfig(config)
		db = stdlib.OpenDB(*config)
	} else {
		db, err = sql.Open("pgx", dsn)
	}
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	if connected != nil {
		connected(ctx)
	}
	return readinessAdmissionError(pgcontract.VerifyServer(ctx, db, postgres.RequiredServerVersionNum))
}

// readinessAdmissionError restates a failed server verification as the
// production admission reason that readiness classification recognizes.
func readinessAdmissionError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, pgcontract.ErrServerVersionMismatch):
		return errors.New(postgres.ReasonServerVersionMismatch)
	case errors.Is(err, pgcontract.ErrDataChecksumsDisabled):
		return errors.New(postgres.ReasonDataChecksumsDisabled)
	case errors.Is(err, pgcontract.ErrLZ4CompressionUnsupported):
		return errors.New(postgres.ReasonLZ4CompressionUnsupported)
	case errors.Is(err, pgcontract.ErrDatabaseCollationMismatch):
		return errors.New(postgres.ReasonDatabaseCollationMismatch)
	default:
		return errors.New(postgres.ReasonAdmissionFailed)
	}
}

// createTemplateDatabase creates an empty database under its name's catalog
// admission and confirms ownership before that admission ends. It then
// establishes the database-local prerequisites migrations rely on. created
// stays true when a later statement fails, which leaves the caller the exact
// cleanup duty.
func createTemplateDatabase(ctx context.Context, adminDSN, name string, confirmed func() error) (bool, error) {
	created := false
	err := postgrescatalog.WithMutation(ctx, adminDSN, name, templateCatalogAdmissionTimeout, func(admin *sql.Conn) error {
		if err := pgcontract.CreateDatabase(ctx, admin, name); err != nil {
			return err
		}
		created = true
		return confirmed()
	})
	if err == nil {
		err = prepareFreshTemplate(ctx, adminDSN, name)
	}
	return created, err
}

// prepareFreshTemplate establishes database-local prerequisites before
// migrations, on a handle and transaction of its own. The cluster already has
// its cluster prerequisites.
func prepareFreshTemplate(ctx context.Context, adminDSN, name string) (resultErr error) {
	config, err := pgx.ParseConfig(adminDSN)
	if err != nil {
		return err
	}
	config.Database = name
	db := stdlib.OpenDB(*config)
	defer func() {
		if err := db.Close(); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("close fresh database prerequisites handle: %w", err))
		}
	}()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = pgcontract.PrepareFreshDatabase(ctx, tx, name); err != nil {
		return err
	}
	return tx.Commit()
}

// adoptSeedTemplate renames a seeded generation's sealed template to the
// owner's template identity under that identity's catalog admission.
// Ownership is confirmed only after the rename commits.
func adoptSeedTemplate(ctx context.Context, adminDSN, name, seed string, confirmed func() error) (bool, error) {
	adopted := false
	err := postgrescatalog.WithMutation(ctx, adminDSN, name, templateCatalogAdmissionTimeout, func(admin *sql.Conn) error {
		if err := pgcontract.AdoptSeedTemplate(ctx, admin, seed, name); err != nil {
			return err
		}
		adopted = true
		return confirmed()
	})
	return adopted, err
}

// sealTemplate finishes the unpublished physical owner's initialization.
// The caller owns the generation and has closed its migration handles; no
// borrower may be admitted until this succeeds. Settling initialization here
// keeps its file-sync backlog out of the first borrower's bounded DROP. Clones
// still use their synchronous WAL commit without an additional checkpoint.
func sealTemplate(ctx context.Context, adminDSN, name string) error {
	if ctx == nil {
		return errors.New("template sealing requires a parent context")
	}
	ctx, cancel := context.WithTimeout(ctx, TemplatePreparationTimeout)
	defer cancel()
	return postgrescatalog.WithMutation(ctx, adminDSN, name, templateCatalogAdmissionTimeout, func(admin *sql.Conn) error {
		return pgcontract.SealTemplate(ctx, admin, name)
	})
}
