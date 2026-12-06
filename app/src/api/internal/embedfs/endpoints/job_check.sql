SELECT 
    initiated, completed
    FROM lake.job
    WHERE 
        keyId = $keyId
        AND
        appId = $appId
        AND
        jobId = $jobId
    ORDER BY initiated DESC
    LIMIT 1
;