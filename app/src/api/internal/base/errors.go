package base

import "uuid"

type ErrorMessage int

const (
	NoError ErrorMessage = iota
	Generic
	// Sorted alpha below this
	CouldNotBeginTransaction
	CouldNotCloseDB
	CouldNotDeleteList
	CouldNotEndTransaction
	CouldNotGetDuckLake
	CouldNotInsertMember
	StatusHealthy
	InvalidJson
	CouldNotInitDB
	CouldNotOpenDB
	OnlyPatientExport
	CachedSnapshotIdError
	CouldNotExportNDJSON
	CouldNotDeleteMember
	CouldNotGetDeletedCount
	CouldNotReadList
	ErrorReadingDBRows
	CouldNotCreateGroup
	RequireAsyncHeader
	IncorrectJobId
	FailedToCheckpoint
	CouldNotModifyMany
)

func (s ErrorMessage) String() string {
	switch s {
	case NoError:
		return "no error"
	case Generic:
		return "generic error message"
	case CouldNotBeginTransaction:
		return "could not begin transaction"
	case CouldNotCloseDB:
		return "could not close db"
	case CouldNotDeleteList:
		return "could not delete list"
	case CouldNotEndTransaction:
		return "could not end transaction"
	case CouldNotGetDuckLake:
		return "could not get the lake"
	case CouldNotInsertMember:
		return "could not insert member"
	case StatusHealthy:
		return "healthy"
	case InvalidJson:
		return "invalid json"
	case CouldNotInitDB:
		return "could not init db"
	case CouldNotOpenDB:
		return "could not open db"
	case OnlyPatientExport:
		return "we only support Patient export at this time"
	case CachedSnapshotIdError:
		return "cached snapshot id error"
	case CouldNotExportNDJSON:
		return "could not export ndjson"
	case CouldNotDeleteMember:
		return "error in deleting member"
	case CouldNotGetDeletedCount:
		return "cannot get number of members deleted"
	case CouldNotReadList:
		return "could not read list"
	case ErrorReadingDBRows:
		return "error reading rows"
	case CouldNotCreateGroup:
		return "could not create group"
	case RequireAsyncHeader:
		return `"prefer" header must be "respond-async"`
	case IncorrectJobId:
		return "incorrect job id"
	case FailedToCheckpoint:
		return "failed to checkpoint"
	case CouldNotModifyMany:
		return "could not modify many rows"
	default:
		return "guru meditation error " + uuid.NewV4().String()
	}
}
