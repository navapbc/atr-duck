#!/usr/bin/env bash


# These values would be set in a secrets manager
# in a deployment context.
# https://stackoverflow.com/questions/45469133/create-json-file-using-jq
export ATRDUCK_APIKEY_ABCD=$(jq -n \
  --arg app_id "abcd" \
  --arg key_id "abcd_key" \
  --arg permission "admin" \
  --arg key "1234567890123456123456789012345612345678901234561234567890123456" \
  '$ARGS.named')

export ATRDUCK_APIKEY_BCDE=$(jq -n \
  --arg app_id "bcde" \
  --arg key_id "bcde_key" \
  --arg permission "admin" \
  --arg key "abcdefghabcdefghabcdefghabcdefghabcdefghabcdefghabcdefghabcdefgh" \
  '$ARGS.named')

export ATRDUCK_APIKEY_CDEF=$(jq -n \
  --arg app_id "cdef" \
  --arg key_id "cdef_key" \
  --arg permission "admin" \
  --arg key "12345678abcdefghabcdefghabcdefghabcdefghabcdefghabcdefgh12345678" \
  '$ARGS.named')


export ATRDUCK_BUFFER_FLUSHWAITSEC=1
export ATRDUCK_BUFFER_LENGTH=2000
export ATRDUCK_GINMODE="debug" # debug or release
export ATRDUCK_ZAPMODE="info" # debug or info
export ATRDUCK_HASH_SEED=42
export ATRDUCK_PROXIES_TRUSTED="TBD"
export ATRDUCK_SERVE_HOST="0.0.0.0"
export ATRDUCK_SERVE_PORT="8888"
export ATRDUCK_STORAGE_PATH="/data"
export ATRDUCK_ARCHIVE_PATH="/archive"
export ATRDUCK_EXPORT_PATH="/export"
# A comma-separated list of CIDRs and IP addresses
export ATRDUCK_PROXIES="172.18.0.0/12"
export ATRDUCK_EVENTUAL_CONSISTENCY_SECONDS=120

export ATRDUCK_LAKES="abcd,bcde,cdef"
export ATRDUCK_POSTGRES_CATALOG="catalog"
export ATRDUCK_POSTGRES_USER="postgres"
export ATRDUCK_POSTGRES_PASSWORD="postgres"
export ATRDUCK_POSTGRES_HOST="db"
export ATRDUCK_DUCK_HOME="/duck-home",
export ATRDUCK_DUCK_TEMP="/duck-temp",

uuid=$(cat /proc/sys/kernel/random/uuid)
echo "ITSLOG UUID: ${uuid}"
export ATRDUCK_INSTANCE_ID="container-${uuid}"

chmod 755 atrduck
./atrduck serve
