SELECT 
    completed
    FROM lake.job_completed
    WHERE 
        keyId = $keyId
        AND
        appId = $appId
        AND
        jobId = $jobId
    ORDER BY completed DESC
    LIMIT 1
;