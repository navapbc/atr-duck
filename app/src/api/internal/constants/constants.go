package constants

const ITSLOG_APPID = "AppId"
const ITSLOG_KEYID = "KeyId"

const OK = "ok"
const ERROR = "error"

const TODAY = "today"
const YESTERDAY = "yesterday"
const CONSOLIDATED = "consolidated"

const ()
const SQL = "sql"
const GOLANG = "golang"
const STARLARK = "starlark"
const SEQUENCE = "sequence"

const (
	Log = iota + 1
	ReadOnly
	Admin
	Test
)

const MINIMUM_API_KEY_LENGTH = 48

const ETL_SUCCESS_VALUE = 0

const ENV_PREFIX = "ATRDUCK_"
const API_KEY_PREFIX = ENV_PREFIX + "APIKEY_"

const SNAPSHOTCACHE_MINUTES = 1

const JOB_SIMULATION_TIME = 10

const CHECKPOINT_COUNT = 50
