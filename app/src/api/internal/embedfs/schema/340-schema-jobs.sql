CREATE TABLE IF NOT EXISTS lake.job_initiated
    (
        keyId TEXT NOT NULL,
        appId TEXT NOT NULL,
        groupId TEXT NOT NULL,
        jobId TEXT NOT NULL,
        groupVersion BIGINT NOT NULL,
        initiated DATETIME DEFAULT now(),
    );

-- DROP TABLE IF EXISTS lake.job_completed;
CREATE TABLE IF NOT EXISTS lake.job_completed
    (
        keyId TEXT NOT NULL,
        appId TEXT NOT NULL,
        groupId TEXT NOT NULL,
        jobId TEXT NOT NULL,
        completed DATETIME DEFAULT now(),
    );