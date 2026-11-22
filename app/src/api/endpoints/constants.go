package endpoints

const LOG_CREATE = "/log/create"
const LOG_CREATE_DATE = "/log/create/date"

const ETL_CREATE = "/etl/create"
const ETL_RUN = "/etl/run"

const SEQUENCE_CREATE = "/sequence/create"
const SEQUENCE_RUN = "/sequence/run"

const METADATA_HEALTH = "/health"
const METADATA_STATUS = "/status"

const SUMMARY_READ = "/summary/read"
const SUMMARY_CREATE = "/summary/create"
const SUMMARY_CLEAR = "/summary/wipe"

const CREATE_LIST = "/atr/list-create"
const ADD_MEMBER = "/Group/:id/$member-add"
const DAVINCI_EXPORT = "/Group/:id/$davinci-data-export"
const DELETE_MEMBER = "/Group/:id/$member-remove"
const READ_LIST = "/atr/list-read"
const SNAPSHOT_LIST = "/atr/list-snap"

var SUMMARY_ALLOWED_KINDS = []string{
	"daily",
	"weekly",
	"monthly",
}

const CONSOLIDATE = "/consolidate"
