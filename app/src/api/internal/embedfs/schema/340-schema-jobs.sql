CREATE TABLE IF NOT EXISTS lake.job
    (
        keyId TEXT NOT NULL,
        appId TEXT NOT NULL,
        groupId TEXT NOT NULL,
        jobId TEXT NOT NULL,
        groupVersion BIGINT NOT NULL,
        initiated DATETIME NOT NULL DEFAULT now(),
        completed DATETIME
    );

