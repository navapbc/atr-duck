CREATE OR REPLACE SECRET lakebucket (
    TYPE s3,
    KEY_ID 'ministack',
    SECRET 'ministack',
    REGION 'us-east-1',
    ENDPOINT 'localhost:4566', 
    URL_STYLE 'path',          
    USE_SSL false             
);