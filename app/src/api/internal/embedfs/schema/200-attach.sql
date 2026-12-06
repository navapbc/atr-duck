ATTACH IF NOT EXISTS
    'ducklake:postgres:dbname={{pgCatalog}} user={{pgUser}} password={{pgPassword}} host={{pgHost}}'
    -- This datapath assumes we are mounting an S3 Files filesystem 
    -- underneath the lake. This way, we do not have to manage creds for 
    -- the bucket here. Otherwise, we would do something like
    -- DATA PATH s3://bucket/app ...
    AS lake (DATA_PATH '{{dataPath}}', METADATA_SCHEMA '{{appId}}');

CALL lake.set_option('data_inlining_row_limit', 10);
