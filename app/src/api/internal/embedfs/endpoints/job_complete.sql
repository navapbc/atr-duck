MERGE INTO lake.job
    USING (
        SELECT 
            now() AS completed
    ) AS updates
    ON (
        keyId = $keyId
        AND
        groupId = $groupId
        AND
        jobId = $jobId
    )    
    WHEN MATCHED THEN UPDATE SET completed = updates.completed
;

-- INSERT INTO lake.job 
--     (keyId, appId, groupId, jobId)
--     VALUES
--     ($keyId, $appId, $groupId, $jobId)
-- ;