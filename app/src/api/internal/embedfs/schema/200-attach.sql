ATTACH IF NOT EXISTS
    'ducklake:postgres:dbname=catalog user=postgres password=postgres host=localhost'
    -- This datapath assumes we are mounting an S3 Files filesystem 
    -- underneath the lake. This way, we do not have to manage creds for 
    -- the bucket here. Otherwise, we would do something like
    -- DATA PATH s3://bucket/app ...
    AS lake (DATA_PATH '{{_datapath}}', METADATA_SCHEMA '{{_app}}');

CALL lake.set_option('data_inlining_row_limit', 10);
