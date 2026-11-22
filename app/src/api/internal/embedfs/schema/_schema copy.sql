INSTALL ducklake FROM core;
LOAD ducklake;
INSTALL httpfs FROM core;
LOAD httpfs;


CREATE OR REPLACE SECRET lakebucket (
    TYPE s3,
    KEY_ID 'ministack',
    SECRET 'ministack',
    REGION 'us-east-1',
    ENDPOINT 'localhost:4566', 
    URL_STYLE 'path',          
    USE_SSL false             
);

ATTACH
    'ducklake:postgres:dbname=catalog user=postgres password=postgres host=localhost'
    AS lake (
        DATA_PATH '/Users/jadudm/.atrduck/data/abcd', 
        OVERRIDE_DATA_PATH true
        );

CALL lake.set_option('data_inlining_row_limit', 0);

CREATE TABLE IF NOT EXISTS lake.attribution 
    (
        key_id TEXT NOT NULL,
        atr_list TEXT NOT NULL,
        bene TEXT NOT NULL
    );
CALL enable_logging(storage = 'stdout');
