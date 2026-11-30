package base

import "uuid"

type ErrorMessage int

const (
	Generic ErrorMessage = iota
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
)

func (s ErrorMessage) String() string {
	switch s {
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
	default:
		return "guru meditation error " + uuid.NewV4().String()
	}
}
