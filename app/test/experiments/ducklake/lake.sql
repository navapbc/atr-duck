INSTALL ducklake FROM core;
LOAD ducklake;
INSTALL httpfs FROM core;
LOAD httpfs;

CREATE OR REPLACE SECRET das_lake (
    TYPE s3,
    KEY_ID 'this-is-the-default-access-key',
    SECRET 'this-is-the-default-secret-key',
    REGION 'garage',
    ENDPOINT 'localhost:3900', -- Omit 'http://' or 'https://'
    URL_STYLE 'path',          -- Required for most local/custom S3 providers
    USE_SSL false              -- Set to true if using HTTPS
);

ATTACH 'ducklake:/Users/jadudm/.atrduck/data/lake_bcde.ducklake' 
    as lake (DATA_PATH 's3://lake/bcde');
CALL lake.set_option('data_inlining_row_limit', 0);


CREATE TABLE IF NOT EXISTS lake.attribution (
    inserted DATETIME DEFAULT now(),
    bene_id TEXT NOT NULL
    );

INSERT INTO lake.attribution (bene_id) VALUES ('bob');
SELECT * FROM lake.attribution;

CREATE TABLE lake.nl_train_stations AS
    FROM 'https://blobs.duckdb.org/nl_stations.csv';

FROM glob('s3://das-lake/atrlake/**/*');

FROM lake.snapshots();