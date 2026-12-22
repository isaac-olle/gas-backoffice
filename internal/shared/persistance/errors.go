package persistance

import "errors"

// ErrAlreadyExists is returned when an insert conflicts with an existing id.
var ErrAlreadyExists = errors.New("persistance: id already exists")

// ErrAlreadyDeleted indicates that a soft deletion found no active row to change.
var ErrAlreadyDeleted = errors.New("persistance: no active row to delete")

// ErrParentUnavailable indicates that an insert found no active owner.
var ErrParentUnavailable = errors.New("persistance: parent is missing or deleted")

// ErrConcurrentModification is returned by a Repository.Save implementation
// when an optimistic-concurrency check (a version column) detects that the
// aggregate was modified by another writer since it was loaded. Infrastructure
// returns this raw sentinel per CLAUDE.md convention; the application service
// layer is responsible for mapping it to an app_errors.ConflictError.
var ErrConcurrentModification = errors.New("persistance: concurrent modification detected")

// ErrTotalNotFound indicates that a global counter does not exist in the totals projection.
var ErrTotalNotFound = errors.New("persistance: total not found")

// ErrDuplicateName indicates a conflicting active name in the owning subscription.
var ErrDuplicateName = errors.New("persistance: duplicate name")
