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

const CREATE_GROUP = "/Group"
const ADD_MEMBER = "/Group/:id/$member-add"
const DAVINCI_EXPORT = "/Group/:id/$davinci-data-export"
const DELETE_MEMBER = "/Group/:id/$member-remove"
const UPDATE_LIST = "/Group/:id"
const JOB_STATUS = "/jobs/:id"

var SUMMARY_ALLOWED_KINDS = []string{
	"daily",
	"weekly",
	"monthly",
}

const CONSOLIDATE = "/consolidate"
