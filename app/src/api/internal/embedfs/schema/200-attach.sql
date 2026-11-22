ATTACH IF NOT EXISTS
    'ducklake:postgres:dbname=catalog user=postgres password=postgres host=localhost'
    AS lake (DATA_PATH '{{_datapath}}', METADATA_SCHEMA '{{_app}}');

CALL lake.set_option('data_inlining_row_limit', 10);

-- This could also be DATA_PATH s3://bucket/app
-- If we use S3 Files, then the filesystem is perhaps easier.