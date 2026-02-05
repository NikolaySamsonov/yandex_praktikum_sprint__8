package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	_ "modernc.org/sqlite"
)

var (
	randSource = rand.NewSource(time.Now().UnixNano())
	randRange  = rand.New(randSource)
)

func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

func openDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	require.NoError(t, db.Ping())

	t.Cleanup(func() {
		_ = db.Close()
	})

	return db
}

func rememberMaxAndCleanup(t *testing.T, db *sql.DB) {
	t.Helper()

	var maxBefore int
	err := db.QueryRow(`SELECT COALESCE(MAX(number), 0) FROM parcel`).Scan(&maxBefore)
	require.NoError(t, err)

	t.Cleanup(func() {
		_, err := db.Exec(`DELETE FROM parcel WHERE number > ?`, maxBefore)
		require.NoError(t, err)
	})
}

func TestAddGetDelete(t *testing.T) {
	db := openDB(t)
	rememberMaxAndCleanup(t, db)

	store := NewParcelStore(db)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)
	parcel.Number = id

	stored, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, parcel, stored)

	err = store.Delete(id)
	require.NoError(t, err)

	_, err = store.Get(id)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

func TestSetAddress(t *testing.T) {
	db := openDB(t)
	rememberMaxAndCleanup(t, db)

	store := NewParcelStore(db)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	newAddress := "new test address"
	err = store.SetAddress(id, newAddress)
	require.NoError(t, err)

	stored, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, newAddress, stored.Address)
}

func TestSetStatus(t *testing.T) {
	db := openDB(t)
	rememberMaxAndCleanup(t, db)

	store := NewParcelStore(db)
	parcel := getTestParcel()

	id, err := store.Add(parcel)
	require.NoError(t, err)
	require.Greater(t, id, 0)

	err = store.SetStatus(id, ParcelStatusSent)
	require.NoError(t, err)

	stored, err := store.Get(id)
	require.NoError(t, err)
	require.Equal(t, ParcelStatusSent, stored.Status)
}

func TestGetByClient(t *testing.T) {
	db := openDB(t)
	rememberMaxAndCleanup(t, db)

	store := NewParcelStore(db)

	parcels := []Parcel{getTestParcel(), getTestParcel(), getTestParcel()}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	for i := range parcels {
		parcels[i].Client = client
	}

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NoError(t, err)
		require.Greater(t, id, 0)

		parcels[i].Number = id
		parcelMap[id] = parcels[i]
	}

	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)
	require.Len(t, storedParcels, len(parcels))

	for _, p := range storedParcels {
		expected, ok := parcelMap[p.Number]
		require.True(t, ok)
		require.Equal(t, expected, p)
	}
}
