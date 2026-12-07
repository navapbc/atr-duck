ATTACH IF NOT EXISTS
    'ducklake:postgres:dbname={{pgCatalog}} user={{pgUser}} password={{pgPassword}} host={{pgHost}}'
    AS lake (
        DATA_PATH '{{dataPath}}', 
        METADATA_SCHEMA '{{appId}}',
        OVERRIDE_DATA_PATH true
        );
CALL lake.set_option('data_inlining_row_limit', 10);
